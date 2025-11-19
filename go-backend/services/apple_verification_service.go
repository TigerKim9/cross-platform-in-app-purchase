package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/iap/go-backend/config"
	"github.com/iap/go-backend/models"
)

type AppleVerificationService struct {
	config     *config.AppleConfig
	httpClient *http.Client
}

type AppleVerifyRequest struct {
	ReceiptData            string `json:"receipt-data"`
	Password               string `json:"password"`
	ExcludeOldTransactions bool   `json:"exclude-old-transactions"`
}

type AppleVerifyResponse struct {
	Status             int                      `json:"status"`
	Environment        string                   `json:"environment"`
	Receipt            *AppleReceipt            `json:"receipt"`
	LatestReceiptInfo  []AppleInAppTransaction  `json:"latest_receipt_info"`
	PendingRenewalInfo []ApplePendingRenewal    `json:"pending_renewal_info"`
}

type AppleReceipt struct {
	BundleID    string                  `json:"bundle_id"`
	InApp       []AppleInAppTransaction `json:"in_app"`
}

type AppleInAppTransaction struct {
	TransactionID           string `json:"transaction_id"`
	OriginalTransactionID   string `json:"original_transaction_id"`
	ProductID               string `json:"product_id"`
	PurchaseDateMS          string `json:"purchase_date_ms"`
	ExpiresDateMS           string `json:"expires_date_ms"`
	IsTrialPeriod           string `json:"is_trial_period"`
	IsInIntroOfferPeriod    string `json:"is_in_intro_offer_period"`
	CancellationDateMS      string `json:"cancellation_date_ms"`
}

type ApplePendingRenewal struct {
	ProductID               string `json:"product_id"`
	AutoRenewProductID      string `json:"auto_renew_product_id"`
	AutoRenewStatus         string `json:"auto_renew_status"`
	ExpirationIntent        string `json:"expiration_intent"`
}

type AppleVerificationResult struct {
	Valid          bool
	TransactionID  string
	ProductID      string
	PurchaseDate   *time.Time
	ExpirationDate *time.Time
	IsSubscription bool
	AutoRenewing   bool
	Status         models.ReceiptStatus
	RawResponse    string
	Error          string
}

func NewAppleVerificationService(cfg *config.AppleConfig) *AppleVerificationService {
	return &AppleVerificationService{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (s *AppleVerificationService) Verify(receiptData string) (*AppleVerificationResult, error) {
	// Try production first
	result, err := s.verifyWithURL(receiptData, s.config.ProductionURL)
	if err != nil {
		return nil, err
	}

	// If status is 21007, retry with sandbox
	if result.Status == 21007 {
		return s.verifyWithURL(receiptData, s.config.SandboxURL)
	}

	return result, nil
}

func (s *AppleVerificationService) verifyWithURL(receiptData, url string) (*AppleVerificationResult, error) {
	reqBody := AppleVerifyRequest{
		ReceiptData:            receiptData,
		Password:               s.config.SharedSecret,
		ExcludeOldTransactions: true,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := s.httpClient.Post(url, "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var appleResp AppleVerifyResponse
	if err := json.Unmarshal(body, &appleResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return s.parseResponse(&appleResp, string(body))
}

func (s *AppleVerificationService) parseResponse(resp *AppleVerifyResponse, rawResponse string) (*AppleVerificationResult, error) {
	result := &AppleVerificationResult{
		RawResponse: rawResponse,
		Status:      models.ReceiptStatusInvalid,
	}

	// Special case for sandbox redirect
	if resp.Status == 21007 {
		result.Status = 21007
		return result, nil
	}

	// Check status
	switch resp.Status {
	case 0:
		result.Valid = true
		result.Status = models.ReceiptStatusValid
	case 21006:
		result.Status = models.ReceiptStatusExpired
		result.Error = "Receipt is expired"
	default:
		result.Status = models.ReceiptStatusInvalid
		result.Error = fmt.Sprintf("Invalid status code: %d", resp.Status)
		return result, nil
	}

	// Get latest transaction
	var latestTx *AppleInAppTransaction
	if len(resp.LatestReceiptInfo) > 0 {
		latestTx = &resp.LatestReceiptInfo[len(resp.LatestReceiptInfo)-1]
		result.IsSubscription = true
	} else if resp.Receipt != nil && len(resp.Receipt.InApp) > 0 {
		latestTx = &resp.Receipt.InApp[len(resp.Receipt.InApp)-1]
	}

	if latestTx != nil {
		result.TransactionID = latestTx.TransactionID
		result.ProductID = latestTx.ProductID

		// Parse purchase date
		if latestTx.PurchaseDateMS != "" {
			purchaseDate := parseAppleTimestamp(latestTx.PurchaseDateMS)
			result.PurchaseDate = &purchaseDate
		}

		// Parse expiration date
		if latestTx.ExpiresDateMS != "" {
			expiresDate := parseAppleTimestamp(latestTx.ExpiresDateMS)
			result.ExpirationDate = &expiresDate
			result.IsSubscription = true

			// Check if expired
			if expiresDate.Before(time.Now()) {
				result.Status = models.ReceiptStatusExpired
			}
		}

		// Check for cancellation
		if latestTx.CancellationDateMS != "" {
			result.Status = models.ReceiptStatusRefunded
		}
	}

	// Check auto-renewal status
	if len(resp.PendingRenewalInfo) > 0 {
		result.AutoRenewing = resp.PendingRenewalInfo[0].AutoRenewStatus == "1"
	}

	return result, nil
}

func parseAppleTimestamp(ms string) time.Time {
	var timestamp int64
	fmt.Sscanf(ms, "%d", &timestamp)
	return time.UnixMilli(timestamp)
}
