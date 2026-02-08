package gmail

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
)

type GmailClient struct {
	service *gmail.Service
}

type EmailAttachment struct {
	Filename string
	Data     []byte
	MimeType string
}

type EmailMessage struct {
	ID          string
	Subject     string
	From        string
	Date        time.Time
	Attachments []EmailAttachment
}

// NewGmailClient creates a new Gmail API client
func NewGmailClient(credentialsFile, tokenFile string) (*GmailClient, error) {
	ctx := context.Background()

	// Read credentials
	b, err := os.ReadFile(credentialsFile)
	if err != nil {
		return nil, fmt.Errorf("unable to read credentials file: %w", err)
	}

	// Parse credentials
	config, err := google.ConfigFromJSON(b, gmail.GmailReadonlyScope)
	if err != nil {
		return nil, fmt.Errorf("unable to parse credentials: %w", err)
	}

	// Get token
	token, err := tokenFromFile(tokenFile)
	if err != nil {
		log.Printf("Getting token from web...")
		token = getTokenFromWeb(config)
		saveToken(tokenFile, token)
	}

	client := config.Client(ctx, token)

	// Create Gmail service
	srv, err := gmail.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("unable to create Gmail service: %w", err)
	}

	return &GmailClient{service: srv}, nil
}

// FetchREWEReceipts fetches emails from REWE containing PDF attachments
func (c *GmailClient) fetchREWEReceipts(since time.Time) ([]EmailMessage, error) {
	user := "me"

	// Build query - search for emails from REWE with PDF attachments
	query := fmt.Sprintf(
		"from:rewe.de has:attachment filename:pdf after:%s",
		since.Format("2006/01/02"),
	)

	// List messages
	resp, err := c.service.Users.Messages.List(user).Q(query).Do()
	if err != nil {
		return nil, fmt.Errorf("unable to retrieve messages: %w", err)
	}

	var messages []EmailMessage

	for _, m := range resp.Messages {
		msg, err := c.service.Users.Messages.Get(user, m.Id).Do()
		if err != nil {
			log.Printf("Error getting message %s: %v", m.Id, err)
			continue
		}

		emailMsg := EmailMessage{
			ID: msg.Id,
		}

		// Extract headers
		for _, header := range msg.Payload.Headers {
			switch header.Name {
			case "Subject":
				emailMsg.Subject = header.Value
			case "From":
				emailMsg.From = header.Value
			case "Date":
				// Parse date - try multiple formats
				emailMsg.Date = parseEmailDate(header.Value)
			}
		}

		// Extract attachments
		emailMsg.Attachments = extractAttachments(c.service, user, msg)

		if len(emailMsg.Attachments) > 0 {
			messages = append(messages, emailMsg)
		}
	}

	return messages, nil
}

// FetchUnprocessedREWEReceipts fetches REWE receipts that haven't been processed
func (c *GmailClient) FetchREWEReceiptsFromLast30Days() ([]EmailMessage, error) {
	// Fetch emails from the last 30 days
	since := time.Now().AddDate(0, 0, -30)
	return c.fetchREWEReceipts(since)
}

// parseEmailDate tries multiple date formats to parse email dates
func parseEmailDate(dateStr string) time.Time {
	formats := []string{
		time.RFC1123Z,
		time.RFC1123,
		"Mon, 2 Jan 2006 15:04:05 -0700",
		"Mon, 02 Jan 2006 15:04:05 -0700",
		time.RFC822Z,
		time.RFC822,
	}

	for _, format := range formats {
		if t, err := time.Parse(format, dateStr); err == nil {
			return t
		}
	}

	log.Printf("Could not parse date: %s, using current time", dateStr)
	return time.Now()
}

// extractAttachments extracts PDF attachments from a message
func extractAttachments(service *gmail.Service, user string, msg *gmail.Message) []EmailAttachment {
	var attachments []EmailAttachment

	var processPart func(*gmail.MessagePart)
	processPart = func(part *gmail.MessagePart) {
		if part.Filename != "" && strings.HasSuffix(strings.ToLower(part.Filename), ".pdf") {
			// This is a PDF attachment
			if part.Body.AttachmentId != "" {
				// Get attachment data
				att, err := service.Users.Messages.Attachments.Get(user, msg.Id, part.Body.AttachmentId).Do()
				if err != nil {
					log.Printf("Error getting attachment: %v", err)
					return
				}

				// Decode base64
				data, err := base64.URLEncoding.DecodeString(att.Data)
				if err != nil {
					log.Printf("Error decoding attachment: %v", err)
					return
				}

				attachments = append(attachments, EmailAttachment{
					Filename: part.Filename,
					Data:     data,
					MimeType: part.MimeType,
				})
			}
		}

		// Process nested parts
		for _, subPart := range part.Parts {
			processPart(subPart)
		}
	}

	//processPart(msg.Payload)

	return attachments
}

// tokenFromFile retrieves a token from a local file
func tokenFromFile(file string) (*oauth2.Token, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	token := &oauth2.Token{}
	err = json.NewDecoder(f).Decode(token)
	return token, err
}

// getTokenFromWeb uses the OAuth2 flow to get a token
func getTokenFromWeb(config *oauth2.Config) *oauth2.Token {
	authURL := config.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
	fmt.Printf("Go to the following link in your browser:\n%v\n", authURL)
	fmt.Println("Enter the authorization code:")

	var authCode string
	if _, err := fmt.Scan(&authCode); err != nil {
		log.Fatalf("Unable to read authorization code: %v", err)
	}

	token, err := config.Exchange(context.TODO(), authCode)
	if err != nil {
		log.Fatalf("Unable to retrieve token from web: %v", err)
	}
	return token
}

// saveToken saves a token to a file
func saveToken(path string, token *oauth2.Token) {
	fmt.Printf("Saving token to: %s\n", path)
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		log.Fatalf("Unable to save token: %v", err)
	}
	defer f.Close()
	json.NewEncoder(f).Encode(token)
}
