package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"strconv"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/maik.proba/data_ingestify/backend/internal/adapters/outbound/gmail"
	"github.com/maik.proba/data_ingestify/backend/internal/domain/models"
	"github.com/maik.proba/data_ingestify/backend/internal/domain/repositories"
)

type TelegramBotService struct {
	bot                *tgbotapi.BotAPI
	chatId             int64
	gmailClient        *gmail.GmailClient
	transactionService *TransactionService
	storeRepo          repositories.StoreRepository
	pdfParserURL       string
}

type PDFParseResponse struct {
	Success  bool   `json:"success"`
	Filename string `json:"filename"`
	Data     struct {
		Store          string  `json:"store"`
		Address        string  `json:"address"`
		City           string  `json:"city"`
		PostalCode     string  `json:"postal_code"`
		Date           string  `json:"date"`
		Time           string  `json:"time"`
		Total          float64 `json:"total"`
		ReceiptNumber  string  `json:"receipt_number"`
		MarketNumber   string  `json:"market_number"`
		RegisterNumber string  `json:"register_number"`
		OperatorNumber string  `json:"operator_number"`
		PaymentMethod  string  `json:"payment_method"`
		BonusBalance   float64 `json:"bonus_balance"`
		Items          []struct {
			Name        string  `json:"name"`
			Price       float64 `json:"price"`
			Quantity    float64 `json:"quantity"`
			UnitPrice   float64 `json:"unit_price"`
			TaxCategory string  `json:"tax_category"`
			IsDiscount  bool    `json:"is_discount"`
			IsDeposit   bool    `json:"is_deposit"`
		} `json:"items"`
		TaxDetails map[string]struct {
			Rate  float64 `json:"rate"`
			Net   float64 `json:"net"`
			Tax   float64 `json:"tax"`
			Gross float64 `json:"gross"`
		} `json:"tax_details"`
	} `json:"data"`
}

func NewTelegramBotService(
	botToken string,
	chatId string,
	gmailClient *gmail.GmailClient,
	transactionService *TransactionService,
	storeRepo repositories.StoreRepository,
	pdfParserURL string,
) (*TelegramBotService, error) {
	bot, err := tgbotapi.NewBotAPI(botToken)
	if err != nil {
		return nil, fmt.Errorf("failed to create bot: %w", err)
	}

	bot.Debug = false // Disable debug to reduce console spam
	log.Printf("Authorized on Telegram as %s", bot.Self.UserName)

	chatIdInt64 := convertStringToInt64(chatId)

	return &TelegramBotService{
		bot:                bot,
		chatId:             chatIdInt64,
		gmailClient:        gmailClient,
		transactionService: transactionService,
		storeRepo:          storeRepo,
		pdfParserURL:       pdfParserURL,
	}, nil
}

func convertStringToInt64(str string) int64 {
	num, err := strconv.ParseInt(str, 10, 64)
	if err != nil {
		fmt.Println("Error:", err)
	}
	return num
}

// Run begins listening for Telegram commands
func (s *TelegramBotService) Run() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := s.bot.GetUpdatesChan(u)

	log.Println("Bot started. Listening for commands...")
	// starting message :D
	msg := tgbotapi.NewMessage(s.chatId, "I am running now btw! 🤘🏻🤓")
	s.bot.Send(msg)

	for update := range updates {
		if update.Message == nil {
			continue
		}

		if !update.Message.IsCommand() {
			continue
		}

		switch update.Message.Command() {
		case "start":
			msg.Text = "Welcome to DataIngestify Bot!\n\nCommands:\n/ingest - Fetch and process REWE receipts from Gmail\n/status - Check bot status"
		case "status":
			msg.Text = "Bot is running! ✅"
		case "ingest":
			s.handleIngestCommand(s.chatId)
			continue
		default:
			msg.Text = "Unknown command. Try /start for help."
		}

		s.bot.Send(msg)
		time.Sleep(500 * time.Millisecond) // Small delay to avoid rate limits
	}
}

// handleIngestCommand processes the /ingest command
func (s *TelegramBotService) handleIngestCommand(chatID int64) {
	// Send initial message
	msg := tgbotapi.NewMessage(chatID, "🔍 Fetching REWE receipts from Gmail...")
	s.bot.Send(msg)
	time.Sleep(1 * time.Second) // Rate limiting

	// Fetch emails from Gmail
	emails, err := s.gmailClient.FetchUnprocessedREWEReceipts()
	if err != nil {
		errorMsg := tgbotapi.NewMessage(chatID, fmt.Sprintf("❌ Error fetching emails: %v", err))
		s.bot.Send(errorMsg)
		log.Printf("Error fetching emails: %v", err)
		return
	}

	if len(emails) == 0 {
		noEmailsMsg := tgbotapi.NewMessage(chatID, "📭 No new REWE receipts found in Gmail.")
		s.bot.Send(noEmailsMsg)
		return
	}

	totalAttachments := s.countAttachments(emails)
	foundMsg := tgbotapi.NewMessage(chatID, fmt.Sprintf("📧 Found %d email(s) with %d PDF attachment(s).\n\n⏳ Processing batch (this may take a minute)...", len(emails), totalAttachments))
	s.bot.Send(foundMsg)
	time.Sleep(1 * time.Second) // Rate limiting

	// Process each email
	processedCount := 0
	errorCount := 0
	processedFiles := []string{}

	for emailIdx, email := range emails {
		for attIdx, attachment := range email.Attachments {
			log.Printf("[%d/%d] Processing: %s", processedCount+1, totalAttachments, attachment.Filename)

			// Parse PDF
			parseResp, err := s.parsePDF(attachment.Data, attachment.Filename)
			if err != nil {
				log.Printf("❌ Error parsing PDF %s: %v", attachment.Filename, err)
				errorCount++
				continue
			}

			// Save to database
			err = s.saveTransaction(parseResp, attachment.Filename)
			if err != nil {
				log.Printf("❌ Error saving transaction for %s: %v", attachment.Filename, err)
				errorCount++
				continue
			}

			processedCount++
			processedFiles = append(processedFiles, fmt.Sprintf("%s (€%.2f)", attachment.Filename, parseResp.Data.Total))
			log.Printf("✅ [%d/%d] Successfully processed %s - Total: €%.2f", processedCount, totalAttachments, attachment.Filename, parseResp.Data.Total)

			// Send progress update every 5 files to avoid rate limiting
			if processedCount%5 == 0 {
				progressMsg := tgbotapi.NewMessage(chatID, fmt.Sprintf("⏳ Progress: %d/%d receipts processed...", processedCount, totalAttachments))
				s.bot.Send(progressMsg)
				time.Sleep(1 * time.Second)
			}

			// Small delay between processing
			time.Sleep(200 * time.Millisecond)

			_ = emailIdx
			_ = attIdx
		}
	}

	// Send detailed summary
	summary := fmt.Sprintf("🎉 Processing Complete!\n\n✅ Successfully processed: %d receipts\n❌ Errors: %d", processedCount, errorCount)

	if processedCount > 0 {
		summary += "\n\n📝 Receipts processed:"
		for i, file := range processedFiles {
			if i < 5 { // Show first 5
				summary += fmt.Sprintf("\n  • %s", file)
			}
		}
		if len(processedFiles) > 5 {
			summary += fmt.Sprintf("\n  ... and %d more", len(processedFiles)-5)
		}
		summary += "\n\n📊 View them at: http://localhost:5173"
	}

	summaryMsg := tgbotapi.NewMessage(chatID, summary)
	s.bot.Send(summaryMsg)
	log.Printf("Ingestion complete: %d processed, %d errors", processedCount, errorCount)
}

// countAttachments counts total PDF attachments across all emails
func (s *TelegramBotService) countAttachments(emails []gmail.EmailMessage) int {
	count := 0
	for _, email := range emails {
		count += len(email.Attachments)
	}
	return count
}

// parsePDF sends PDF to parser service and returns parsed data
func (s *TelegramBotService) parsePDF(pdfData []byte, filename string) (*PDFParseResponse, error) {
	// Create multipart form
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return nil, fmt.Errorf("error creating form file: %w", err)
	}

	_, err = io.Copy(part, bytes.NewReader(pdfData))
	if err != nil {
		return nil, fmt.Errorf("error copying file data: %w", err)
	}

	writer.Close()

	// Send request to PDF parser
	req, err := http.NewRequest("POST", s.pdfParserURL+"/parse", body)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("parser returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	// Parse response
	var parseResp PDFParseResponse
	if err := json.NewDecoder(resp.Body).Decode(&parseResp); err != nil {
		return nil, fmt.Errorf("error decoding response: %w", err)
	}

	if !parseResp.Success {
		return nil, fmt.Errorf("parser failed to process PDF")
	}

	return &parseResp, nil
}

// saveTransaction saves parsed receipt data to database
func (s *TelegramBotService) saveTransaction(parseResp *PDFParseResponse, filename string) error {
	ctx := context.Background()

	// Get or create store
	store, err := s.transactionService.GetOrCreateStore(ctx, parseResp.Data.Store, "Supermarket")
	if err != nil {
		return fmt.Errorf("error getting store: %w", err)
	}

	// Parse date
	var transactionDate *time.Time
	if parseResp.Data.Date != "" {
		t, err := time.Parse("02.01.2006", parseResp.Data.Date)
		if err == nil {
			transactionDate = &t
		} else {
			log.Printf("Could not parse date %s: %v", parseResp.Data.Date, err)
		}
	}

	// Build transaction request
	req := &models.CreateTransactionRequest{
		StoreID:         &store.ID,
		TransactionDate: transactionDate,
		TransactionTime: &parseResp.Data.Time,
		TotalAmount:     parseResp.Data.Total,
		Currency:        "EUR",
		Source:          "telegram_gmail",
		LineItems:       []models.CreateLineItemRequest{},
	}

	// Add line items (skip discounts and deposits for now to avoid complexity)
	for _, item := range parseResp.Data.Items {
		if item.IsDiscount || item.IsDeposit {
			continue
		}

		req.LineItems = append(req.LineItems, models.CreateLineItemRequest{
			ProductName: item.Name,
			Quantity:    item.Quantity,
			UnitPrice:   item.UnitPrice,
			TotalPrice:  item.Price,
		})
	}

	// Create transaction
	transaction, err := s.transactionService.CreateTransaction(ctx, req)
	if err != nil {
		return fmt.Errorf("error creating transaction: %w", err)
	}

	log.Printf("✅ Saved transaction %s with %d items", transaction.ID, len(req.LineItems))
	return nil
}
