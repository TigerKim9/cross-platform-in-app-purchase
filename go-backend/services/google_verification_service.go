package services

import (
	"context"
	"fmt"
	"time"

	"github.com/iap/go-backend/config"
	"github.com/iap/go-backend/models"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/androidpublisher/v3"
	"google.golang.org/api/option"
)

type GoogleVerificationService struct {
	config  *config.GoogleConfig
	service *androidpublisher.Service
}

type GoogleVerificationResult struct {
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

func NewGoogleVerificationService(cfg *config.GoogleConfig) (*GoogleVerificationService, error) {
	ctx := context.Background()

	// Create service using service account key
	service, err := androidpublisher.NewService(ctx,
		option.WithCredentialsFile(cfg.ServiceAccountKeyPath),
		option.WithScopes(androidpublisher.AndroidpublisherScope),
	)
	if err != nil {
		// If service account key is not configured, create a placeholder
		// This allows the app to start without Google verification configured
		return &GoogleVerificationService{
			config:  cfg,
			service: nil,
		}, nil
	}

	return &GoogleVerificationService{
		config:  cfg,
		service: service,
	}, nil
}

func (s *GoogleVerificationService) VerifySubscription(packageName, subscriptionID, purchaseToken string) (*GoogleVerificationResult, error) {
	if s.service == nil {
		return &GoogleVerificationResult{
			Valid:  false,
			Status: models.ReceiptStatusInvalid,
			Error:  "Google Play verification service not configured",
		}, nil
	}

	ctx := context.Background()

	resp, err := s.service.Purchases.Subscriptions.Get(packageName, subscriptionID, purchaseToken).Context(ctx).Do()
	if err != nil {
		return &GoogleVerificationResult{
			Valid:  false,
			Status: models.ReceiptStatusInvalid,
			Error:  fmt.Sprintf("Failed to verify subscription: %v", err),
		}, nil
	}

	result := &GoogleVerificationResult{
		Valid:          true,
		TransactionID:  resp.OrderId,
		ProductID:      subscriptionID,
		IsSubscription: true,
		AutoRenewing:   resp.AutoRenewing,
		Status:         models.ReceiptStatusValid,
	}

	// Parse start time
	if resp.StartTimeMillis > 0 {
		startTime := time.UnixMilli(resp.StartTimeMillis)
		result.PurchaseDate = &startTime
	}

	// Parse expiry time
	if resp.ExpiryTimeMillis > 0 {
		expiryTime := time.UnixMilli(resp.ExpiryTimeMillis)
		result.ExpirationDate = &expiryTime

		// Check if expired
		if expiryTime.Before(time.Now()) {
			result.Status = models.ReceiptStatusExpired
		}
	}

	// Check payment state
	// 0 - Payment pending, 1 - Payment received, 2 - Free trial, 3 - Pending deferred upgrade/downgrade
	if resp.PaymentState != nil && *resp.PaymentState == 0 {
		result.Status = models.ReceiptStatusPending
	}

	// Check cancellation
	if resp.CancelReason != nil && *resp.CancelReason > 0 {
		result.Status = models.ReceiptStatusRefunded
	}

	return result, nil
}

func (s *GoogleVerificationService) VerifyProduct(packageName, productID, purchaseToken string) (*GoogleVerificationResult, error) {
	if s.service == nil {
		return &GoogleVerificationResult{
			Valid:  false,
			Status: models.ReceiptStatusInvalid,
			Error:  "Google Play verification service not configured",
		}, nil
	}

	ctx := context.Background()

	resp, err := s.service.Purchases.Products.Get(packageName, productID, purchaseToken).Context(ctx).Do()
	if err != nil {
		return &GoogleVerificationResult{
			Valid:  false,
			Status: models.ReceiptStatusInvalid,
			Error:  fmt.Sprintf("Failed to verify product: %v", err),
		}, nil
	}

	result := &GoogleVerificationResult{
		Valid:          true,
		TransactionID:  resp.OrderId,
		ProductID:      productID,
		IsSubscription: false,
		Status:         models.ReceiptStatusValid,
	}

	// Parse purchase time
	if resp.PurchaseTimeMillis > 0 {
		purchaseTime := time.UnixMilli(resp.PurchaseTimeMillis)
		result.PurchaseDate = &purchaseTime
	}

	// Check purchase state
	// 0 - Purchased, 1 - Canceled, 2 - Pending
	switch resp.PurchaseState {
	case 0:
		result.Status = models.ReceiptStatusValid
	case 1:
		result.Status = models.ReceiptStatusRefunded
	case 2:
		result.Status = models.ReceiptStatusPending
	}

	return result, nil
}

// Helper function to initialize Google credentials from JSON
func initGoogleCredentials(keyPath string) (*google.Credentials, error) {
	ctx := context.Background()
	return google.FindDefaultCredentials(ctx, androidpublisher.AndroidpublisherScope)
}
