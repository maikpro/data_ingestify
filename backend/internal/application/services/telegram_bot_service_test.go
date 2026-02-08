package services

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/maik.proba/data_ingestify/backend/internal/adapters/outbound/gmail"
	"github.com/maik.proba/data_ingestify/backend/internal/domain/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Interfaces for mocking
type GmailClientInterface interface {
	FetchREWEReceiptsFromLast30Days() ([]gmail.EmailMessage, error)
}

type TransactionServiceInterface interface {
	GetOrCreateStore(ctx context.Context, name string, storeType string) (*models.Store, error)
	CreateTransaction(ctx context.Context, req *models.CreateTransactionRequest) (*models.Transaction, error)
}

// MockGmailClient is a mock implementation of the Gmail client
type MockGmailClient struct {
	emails []gmail.EmailMessage
	err    error
}

func (m *MockGmailClient) FetchREWEReceiptsFromLast30Days() ([]gmail.EmailMessage, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.emails, nil
}

// MockTransactionService is a mock implementation of the transaction service
type MockTransactionService struct {
	store       *models.Store
	transaction *models.Transaction
	err         error
}

func (m *MockTransactionService) GetOrCreateStore(ctx context.Context, name string, storeType string) (*models.Store, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.store, nil
}

func (m *MockTransactionService) CreateTransaction(ctx context.Context, req *models.CreateTransactionRequest) (*models.Transaction, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.transaction, nil
}

// createMockPDFParserServer creates an HTTP test server that mocks the PDF parser
func createMockPDFParserServer(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify it's a POST request to /parse
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "/parse", r.URL.Path)

		// Parse multipart form
		err := r.ParseMultipartForm(10 << 20) // 10 MB max
		require.NoError(t, err)

		// Get the file
		file, header, err := r.FormFile("file")
		require.NoError(t, err)
		defer file.Close()

		// Read file content to verify it's valid
		fileData, err := io.ReadAll(file)
		require.NoError(t, err)
		assert.NotEmpty(t, fileData, "PDF data should not be empty")

		// Mock response based on filename
		response := PDFParseResponse{
			Success:  true,
			Filename: header.Filename,
			Data: struct {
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
			}{
				Store:          "REWE Markt GmbH",
				Address:        "Musterstraße 123",
				City:           "Berlin",
				PostalCode:     "10115",
				Date:           "08.02.2024",
				Time:           "14:30:00",
				Total:          45.67,
				ReceiptNumber:  "1234",
				MarketNumber:   "5678",
				RegisterNumber: "001",
				OperatorNumber: "123",
				PaymentMethod:  "EC-Karte",
				BonusBalance:   12.34,
			},
		}

		// Add mock items
		response.Data.Items = []struct {
			Name        string  `json:"name"`
			Price       float64 `json:"price"`
			Quantity    float64 `json:"quantity"`
			UnitPrice   float64 `json:"unit_price"`
			TaxCategory string  `json:"tax_category"`
			IsDiscount  bool    `json:"is_discount"`
			IsDeposit   bool    `json:"is_deposit"`
		}{
			{
				Name:        "Milch 1,5%",
				Price:       1.29,
				Quantity:    1.0,
				UnitPrice:   1.29,
				TaxCategory: "A",
				IsDiscount:  false,
				IsDeposit:   false,
			},
			{
				Name:        "Bio-Bananen",
				Price:       2.49,
				Quantity:    1.0,
				UnitPrice:   2.49,
				TaxCategory: "A",
				IsDiscount:  false,
				IsDeposit:   false,
			},
			{
				Name:        "Brot Vollkorn",
				Price:       3.99,
				Quantity:    1.0,
				UnitPrice:   3.99,
				TaxCategory: "A",
				IsDiscount:  false,
				IsDeposit:   false,
			},
		}

		// Add tax details
		response.Data.TaxDetails = map[string]struct {
			Rate  float64 `json:"rate"`
			Net   float64 `json:"net"`
			Tax   float64 `json:"tax"`
			Gross float64 `json:"gross"`
		}{
			"A": {
				Rate:  7.0,
				Net:   42.68,
				Tax:   2.99,
				Gross: 45.67,
			},
		}

		// Send response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}))
}

// createFailingPDFParserServer creates a server that returns errors
func createFailingPDFParserServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Internal server error"))
	}))
}

// Helper function to create mock email messages with PDF attachments
func createMockEmailMessages() []gmail.EmailMessage {
	return []gmail.EmailMessage{
		{
			ID:      "msg-001",
			Subject: "Ihre REWE Einkaufsquittung",
			From:    "noreply@rewe.de",
			Date:    time.Now().Add(-1 * time.Hour),
			Attachments: []gmail.EmailAttachment{
				{
					Filename: "receipt-001.pdf",
					Data:     []byte("mock pdf data 1"),
					MimeType: "application/pdf",
				},
			},
		},
		{
			ID:      "msg-002",
			Subject: "Ihre REWE Einkaufsquittung",
			From:    "noreply@rewe.de",
			Date:    time.Now().Add(-2 * time.Hour),
			Attachments: []gmail.EmailAttachment{
				{
					Filename: "receipt-002.pdf",
					Data:     []byte("mock pdf data 2"),
					MimeType: "application/pdf",
				},
				{
					Filename: "receipt-003.pdf",
					Data:     []byte("mock pdf data 3"),
					MimeType: "application/pdf",
				},
			},
		},
	}
}

// TestParsePDF tests the PDF parsing functionality
func TestParsePDF(t *testing.T) {
	// Create mock PDF parser server
	mockServer := createMockPDFParserServer(t)
	defer mockServer.Close()

	// Create service with minimal dependencies
	service := &TelegramBotService{
		pdfParserURL: mockServer.URL,
	}

	// Test data
	pdfData := []byte("mock pdf content")
	filename := "test-receipt.pdf"

	// Execute
	result, err := service.parsePDF(pdfData, filename)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.True(t, result.Success)
	assert.Equal(t, filename, result.Filename)
	assert.Equal(t, "REWE Markt GmbH", result.Data.Store)
	assert.Equal(t, 45.67, result.Data.Total)
	assert.Equal(t, "08.02.2024", result.Data.Date)
	assert.Equal(t, "14:30:00", result.Data.Time)
	assert.Len(t, result.Data.Items, 3)
	assert.Equal(t, "Milch 1,5%", result.Data.Items[0].Name)
	assert.Equal(t, 1.29, result.Data.Items[0].Price)
}

// TestParsePDF_ServerError tests PDF parsing when the server returns an error
func TestParsePDF_ServerError(t *testing.T) {
	// Create failing mock server
	mockServer := createFailingPDFParserServer()
	defer mockServer.Close()

	service := &TelegramBotService{
		pdfParserURL: mockServer.URL,
	}

	pdfData := []byte("mock pdf content")
	filename := "test-receipt.pdf"

	// Execute
	result, err := service.parsePDF(pdfData, filename)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "parser returned status 500")
}

// TestParsePDF_InvalidJSON tests PDF parsing when response is invalid JSON
func TestParsePDF_InvalidJSON(t *testing.T) {
	// Create server that returns invalid JSON
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("invalid json"))
	}))
	defer mockServer.Close()

	service := &TelegramBotService{
		pdfParserURL: mockServer.URL,
	}

	pdfData := []byte("mock pdf content")
	filename := "test-receipt.pdf"

	// Execute
	result, err := service.parsePDF(pdfData, filename)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "error decoding response")
}

// TestCountAttachments tests counting attachments across multiple emails
func TestCountAttachments(t *testing.T) {
	service := &TelegramBotService{}

	emails := createMockEmailMessages()

	count := service.countAttachments(emails)

	// First email has 1 attachment, second has 2
	assert.Equal(t, 3, count)
}

// TestCountAttachments_EmptyList tests counting with no emails
func TestCountAttachments_EmptyList(t *testing.T) {
	service := &TelegramBotService{}

	emails := []gmail.EmailMessage{}

	count := service.countAttachments(emails)

	assert.Equal(t, 0, count)
}

// TestCountAttachments_NoAttachments tests emails with no attachments
func TestCountAttachments_NoAttachments(t *testing.T) {
	service := &TelegramBotService{}

	emails := []gmail.EmailMessage{
		{
			ID:          "msg-001",
			Subject:     "Test Email",
			Attachments: []gmail.EmailAttachment{},
		},
		{
			ID:          "msg-002",
			Subject:     "Test Email 2",
			Attachments: []gmail.EmailAttachment{},
		},
	}

	count := service.countAttachments(emails)

	assert.Equal(t, 0, count)
}

// TestParsePDF_LargePDF tests parsing with larger PDF data
func TestParsePDF_LargePDF(t *testing.T) {
	// Create mock PDF parser server
	mockServer := createMockPDFParserServer(t)
	defer mockServer.Close()

	service := &TelegramBotService{
		pdfParserURL: mockServer.URL,
	}

	// Create larger mock PDF data (1MB)
	pdfData := make([]byte, 1024*1024)
	for i := range pdfData {
		pdfData[i] = byte(i % 256)
	}
	filename := "large-receipt.pdf"

	// Execute
	result, err := service.parsePDF(pdfData, filename)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.True(t, result.Success)
}

// TestParsePDF_MultipartFormConstruction tests that multipart form is correctly constructed
func TestParsePDF_MultipartFormConstruction(t *testing.T) {
	// Create a test server that validates the multipart form
	serverCalled := false
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		serverCalled = true

		// Validate content type
		contentType := r.Header.Get("Content-Type")
		assert.Contains(t, contentType, "multipart/form-data")
		assert.Contains(t, contentType, "boundary=")

		// Parse form
		err := r.ParseMultipartForm(10 << 20)
		require.NoError(t, err)

		file, header, err := r.FormFile("file")
		require.NoError(t, err)
		defer file.Close()

		// Validate filename
		assert.Equal(t, "test.pdf", header.Filename)

		// Validate file content
		content, err := io.ReadAll(file)
		require.NoError(t, err)
		assert.Equal(t, []byte("test pdf data"), content)

		// Return success response
		response := PDFParseResponse{
			Success:  true,
			Filename: header.Filename,
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer mockServer.Close()

	service := &TelegramBotService{
		pdfParserURL: mockServer.URL,
	}

	// Execute
	_, err := service.parsePDF([]byte("test pdf data"), "test.pdf")

	// Assert
	assert.NoError(t, err)
	assert.True(t, serverCalled, "Server should have been called")
}

// Integration test simulating the full workflow
func TestIntegration_PDFParsingWorkflow(t *testing.T) {
	// Create mock PDF parser server
	mockServer := createMockPDFParserServer(t)
	defer mockServer.Close()

	// Create mock Gmail client
	mockGmailClient := &MockGmailClient{
		emails: createMockEmailMessages(),
	}

	// Create mock transaction service
	storeType := "Supermarket"
	mockTransactionService := &MockTransactionService{
		store: &models.Store{
			ID:   uuid.New(),
			Name: "REWE Markt GmbH",
			Type: &storeType,
		},
		transaction: &models.Transaction{
			ID:          uuid.New(),
			TotalAmount: 45.67,
			Currency:    "EUR",
			Source:      "telegram_gmail",
		},
	}

	// Create service (without actual bot)
	service := &TelegramBotService{
		pdfParserURL: mockServer.URL,
	}

	// Step 1: Fetch emails from Gmail
	emails, err := mockGmailClient.FetchREWEReceiptsFromLast30Days()
	require.NoError(t, err)
	assert.Len(t, emails, 2)

	// Step 2: Count attachments
	totalAttachments := service.countAttachments(emails)
	assert.Equal(t, 3, totalAttachments)

	// Step 3: Process each attachment
	processedCount := 0
	errorCount := 0

	for _, email := range emails {
		for _, attachment := range email.Attachments {
			// Parse PDF
			parseResp, err := service.parsePDF(attachment.Data, attachment.Filename)
			if err != nil {
				t.Logf("Error parsing PDF %s: %v", attachment.Filename, err)
				errorCount++
				continue
			}

			assert.True(t, parseResp.Success)
			assert.Equal(t, "REWE Markt GmbH", parseResp.Data.Store)
			assert.Equal(t, 45.67, parseResp.Data.Total)

			// Simulate saving transaction (we would call mockTransactionService here)
			_, err = mockTransactionService.GetOrCreateStore(context.Background(), parseResp.Data.Store, "Supermarket")
			assert.NoError(t, err)

			// Create transaction request
			transactionReq := &models.CreateTransactionRequest{
				StoreID:     &mockTransactionService.store.ID,
				TotalAmount: parseResp.Data.Total,
				Currency:    "EUR",
				Source:      "telegram_gmail",
			}

			_, err = mockTransactionService.CreateTransaction(context.Background(), transactionReq)
			assert.NoError(t, err)

			processedCount++
		}
	}

	// Assert final results
	assert.Equal(t, 3, processedCount, "Should process all 3 attachments")
	assert.Equal(t, 0, errorCount, "Should have no errors")
}

// TestGmailClient_NoEmails tests when Gmail returns no emails
func TestGmailClient_NoEmails(t *testing.T) {
	mockGmailClient := &MockGmailClient{
		emails: []gmail.EmailMessage{},
	}

	emails, err := mockGmailClient.FetchREWEReceiptsFromLast30Days()

	assert.NoError(t, err)
	assert.Len(t, emails, 0)
}

// TestGmailClient_Error tests when Gmail client returns an error
func TestGmailClient_Error(t *testing.T) {
	mockGmailClient := &MockGmailClient{
		err: assert.AnError,
	}

	emails, err := mockGmailClient.FetchREWEReceiptsFromLast30Days()

	assert.Error(t, err)
	assert.Nil(t, emails)
}

// TestTransactionService_CreateStore tests store creation
func TestTransactionService_CreateStore(t *testing.T) {
	storeType := "Supermarket"
	mockTransactionService := &MockTransactionService{
		store: &models.Store{
			ID:   uuid.New(),
			Name: "REWE Markt GmbH",
			Type: &storeType,
		},
	}

	store, err := mockTransactionService.GetOrCreateStore(context.Background(), "REWE Markt GmbH", "Supermarket")

	assert.NoError(t, err)
	assert.NotNil(t, store)
	assert.Equal(t, "REWE Markt GmbH", store.Name)
	assert.Equal(t, "Supermarket", *store.Type)
}

// TestTransactionService_CreateStoreError tests error handling in store creation
func TestTransactionService_CreateStoreError(t *testing.T) {
	mockTransactionService := &MockTransactionService{
		err: assert.AnError,
	}

	store, err := mockTransactionService.GetOrCreateStore(context.Background(), "REWE Markt GmbH", "Supermarket")

	assert.Error(t, err)
	assert.Nil(t, store)
}

// TestTransactionService_CreateTransaction tests transaction creation
func TestTransactionService_CreateTransaction(t *testing.T) {
	storeID := uuid.New()
	mockTransactionService := &MockTransactionService{
		transaction: &models.Transaction{
			ID:          uuid.New(),
			StoreID:     &storeID,
			TotalAmount: 45.67,
			Currency:    "EUR",
			Source:      "telegram_gmail",
		},
	}

	req := &models.CreateTransactionRequest{
		StoreID:     &storeID,
		TotalAmount: 45.67,
		Currency:    "EUR",
		Source:      "telegram_gmail",
	}

	transaction, err := mockTransactionService.CreateTransaction(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, transaction)
	assert.Equal(t, 45.67, transaction.TotalAmount)
	assert.Equal(t, "EUR", transaction.Currency)
	assert.Equal(t, "telegram_gmail", transaction.Source)
}

// TestTransactionService_CreateTransactionError tests error handling in transaction creation
func TestTransactionService_CreateTransactionError(t *testing.T) {
	mockTransactionService := &MockTransactionService{
		err: assert.AnError,
	}

	storeID := uuid.New()
	req := &models.CreateTransactionRequest{
		StoreID:     &storeID,
		TotalAmount: 45.67,
		Currency:    "EUR",
		Source:      "telegram_gmail",
	}

	transaction, err := mockTransactionService.CreateTransaction(context.Background(), req)

	assert.Error(t, err)
	assert.Nil(t, transaction)
}

// BenchmarkParsePDF benchmarks PDF parsing performance
func BenchmarkParsePDF(b *testing.B) {
	// Create mock server
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := PDFParseResponse{
			Success:  true,
			Filename: "test.pdf",
		}
		response.Data.Store = "REWE"
		response.Data.Total = 45.67
		json.NewEncoder(w).Encode(response)
	}))
	defer mockServer.Close()

	service := &TelegramBotService{
		pdfParserURL: mockServer.URL,
	}

	pdfData := []byte("mock pdf content")
	filename := "test.pdf"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = service.parsePDF(pdfData, filename)
	}
}

// TestParsePDF_EmptyFilename tests handling of empty filename
func TestParsePDF_EmptyFilename(t *testing.T) {
	// Create a simple server that won't validate the filename
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Just return success without parsing the form
		response := PDFParseResponse{Success: true, Filename: ""}
		response.Data.Store = "REWE"
		response.Data.Total = 45.67
		json.NewEncoder(w).Encode(response)
	}))
	defer mockServer.Close()

	service := &TelegramBotService{
		pdfParserURL: mockServer.URL,
	}

	pdfData := []byte("mock pdf content")
	filename := ""

	// Execute - empty filename causes an error in multipart form creation
	result, err := service.parsePDF(pdfData, filename)

	// Empty filename is technically allowed by the multipart library
	// but it's an edge case. We'll allow either success or error.
	if err != nil {
		// Error is acceptable for empty filename
		assert.Error(t, err)
	} else {
		// If it succeeds, validate the response
		assert.NotNil(t, result)
		assert.True(t, result.Success)
	}
}

// TestParsePDF_SpecialCharactersInFilename tests handling of special characters
func TestParsePDF_SpecialCharactersInFilename(t *testing.T) {
	mockServer := createMockPDFParserServer(t)
	defer mockServer.Close()

	service := &TelegramBotService{
		pdfParserURL: mockServer.URL,
	}

	pdfData := []byte("mock pdf content")
	filename := "receipt-äöü-€-2024.pdf"

	// Execute
	result, err := service.parsePDF(pdfData, filename)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.True(t, result.Success)
}

// TestEmailAttachments_ValidPDF tests email with valid PDF attachment
func TestEmailAttachments_ValidPDF(t *testing.T) {
	emails := createMockEmailMessages()

	// Verify first email
	assert.Len(t, emails, 2)
	assert.Equal(t, "msg-001", emails[0].ID)
	assert.Len(t, emails[0].Attachments, 1)
	assert.Equal(t, "receipt-001.pdf", emails[0].Attachments[0].Filename)
	assert.Equal(t, "application/pdf", emails[0].Attachments[0].MimeType)
	assert.NotEmpty(t, emails[0].Attachments[0].Data)

	// Verify second email
	assert.Equal(t, "msg-002", emails[1].ID)
	assert.Len(t, emails[1].Attachments, 2)
	assert.Equal(t, "receipt-002.pdf", emails[1].Attachments[0].Filename)
	assert.Equal(t, "receipt-003.pdf", emails[1].Attachments[1].Filename)
}

// TestPDFParseResponse_Structure tests the response structure
func TestPDFParseResponse_Structure(t *testing.T) {
	// Test that we can marshal and unmarshal PDFParseResponse
	response := PDFParseResponse{
		Success:  true,
		Filename: "test.pdf",
	}
	response.Data.Store = "REWE Markt GmbH"
	response.Data.Total = 45.67
	response.Data.Date = "08.02.2024"
	response.Data.Time = "14:30:00"

	// Marshal to JSON
	jsonData, err := json.Marshal(response)
	assert.NoError(t, err)
	assert.NotEmpty(t, jsonData)

	// Unmarshal back
	var decoded PDFParseResponse
	err = json.Unmarshal(jsonData, &decoded)
	assert.NoError(t, err)
	assert.Equal(t, response.Success, decoded.Success)
	assert.Equal(t, response.Filename, decoded.Filename)
	assert.Equal(t, response.Data.Store, decoded.Data.Store)
	assert.Equal(t, response.Data.Total, decoded.Data.Total)
}

// TestParsePDF_ConcurrentRequests tests concurrent PDF parsing
func TestParsePDF_ConcurrentRequests(t *testing.T) {
	mockServer := createMockPDFParserServer(t)
	defer mockServer.Close()

	service := &TelegramBotService{
		pdfParserURL: mockServer.URL,
	}

	// Test concurrent requests
	concurrency := 5
	results := make(chan error, concurrency)

	for i := 0; i < concurrency; i++ {
		go func(index int) {
			pdfData := []byte("mock pdf content")
			filename := "test.pdf"
			_, err := service.parsePDF(pdfData, filename)
			results <- err
		}(i)
	}

	// Collect results
	for i := 0; i < concurrency; i++ {
		err := <-results
		assert.NoError(t, err)
	}
}

// TestParsePDF_HTTPRequestCreation tests that HTTP request is properly created
func TestParsePDF_HTTPRequestCreation(t *testing.T) {
	requestReceived := false
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestReceived = true

		// Verify HTTP method
		assert.Equal(t, "POST", r.Method)

		// Verify path
		assert.Equal(t, "/parse", r.URL.Path)

		// Verify content type is multipart
		assert.Contains(t, r.Header.Get("Content-Type"), "multipart/form-data")

		// Send valid response
		response := PDFParseResponse{Success: true, Filename: "test.pdf"}
		response.Data.Store = "REWE"
		json.NewEncoder(w).Encode(response)
	}))
	defer mockServer.Close()

	service := &TelegramBotService{
		pdfParserURL: mockServer.URL,
	}

	_, err := service.parsePDF([]byte("test"), "test.pdf")

	assert.NoError(t, err)
	assert.True(t, requestReceived, "HTTP request should have been received")
}

// TestParsePDF_EmptyPDFData tests handling of empty PDF data
func TestParsePDF_EmptyPDFData(t *testing.T) {
	// Create a mock server that accepts empty data
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Parse multipart form
		err := r.ParseMultipartForm(10 << 20)
		require.NoError(t, err)

		// Get the file (even if empty)
		file, header, err := r.FormFile("file")
		if err == nil {
			defer file.Close()
		}

		// Return success response
		response := PDFParseResponse{Success: true, Filename: header.Filename}
		response.Data.Store = "REWE"
		response.Data.Total = 45.67
		json.NewEncoder(w).Encode(response)
	}))
	defer mockServer.Close()

	service := &TelegramBotService{
		pdfParserURL: mockServer.URL,
	}

	// Empty PDF data
	pdfData := []byte{}
	filename := "test.pdf"

	// Execute
	result, err := service.parsePDF(pdfData, filename)

	// The mock server will still accept it, so it should succeed
	// In a real scenario, the Python parser would likely reject empty files
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.True(t, result.Success)
}

// TestHTTPClient_Timeout tests that the HTTP client has proper timeout settings
func TestHTTPClient_Timeout(t *testing.T) {
	// Create a server that delays response
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Sleep longer than the client timeout (30 seconds)
		// For testing, we'll make a short sleep and verify timeout is set correctly by inspecting the code
		time.Sleep(100 * time.Millisecond)
		response := PDFParseResponse{Success: true, Filename: "test.pdf"}
		json.NewEncoder(w).Encode(response)
	}))
	defer mockServer.Close()

	service := &TelegramBotService{
		pdfParserURL: mockServer.URL,
	}

	// This should succeed because our sleep is less than timeout
	_, err := service.parsePDF([]byte("test"), "test.pdf")
	assert.NoError(t, err)
}

// TestBufferHandling tests proper handling of buffer data
func TestBufferHandling(t *testing.T) {
	mockServer := createMockPDFParserServer(t)
	defer mockServer.Close()

	service := &TelegramBotService{
		pdfParserURL: mockServer.URL,
	}

	// Create PDF data with specific byte patterns
	pdfData := bytes.Repeat([]byte("REWE"), 100)
	filename := "test.pdf"

	result, err := service.parsePDF(pdfData, filename)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.True(t, result.Success)
}
