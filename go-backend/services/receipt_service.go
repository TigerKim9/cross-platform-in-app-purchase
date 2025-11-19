package services

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/iap/go-backend/dto"
	"github.com/iap/go-backend/models"
	"github.com/iap/go-backend/repository"
)

type ReceiptService struct {
	receiptRepo         *repository.ReceiptRepository
	subscriptionRepo    *repository.SubscriptionRepository
	appleVerification   *AppleVerificationService
	googleVerification  *GoogleVerificationService
}

func NewReceiptService(
	receiptRepo *repository.ReceiptRepository,
	subscriptionRepo *repository.SubscriptionRepository,
	appleVerification *AppleVerificationService,
	googleVerification *GoogleVerificationService,
) *ReceiptService {
	return &ReceiptService{
		receiptRepo:         receiptRepo,
		subscriptionRepo:    subscriptionRepo,
		appleVerification:   appleVerification,
		googleVerification:  googleVerification,
	}
}

func (s *ReceiptService) VerifyReceipt(req *dto.VerifyReceiptRequest) (*dto.VerifyReceiptResponse, error) {
	var result *dto.VerifyReceiptResponse

	switch req.Platform {
	case "APPLE":
		result = s.verifyAppleReceipt(req)
	case "GOOGLE":
		result = s.verifyGoogleReceipt(req)
	default:
		return &dto.VerifyReceiptResponse{
			Success: false,
			Message: fmt.Sprintf("Unsupported platform: %s", req.Platform),
		}, nil
	}

	return result, nil
}

func (s *ReceiptService) verifyAppleReceipt(req *dto.VerifyReceiptRequest) *dto.VerifyReceiptResponse {
	verifyResult, err := s.appleVerification.Verify(req.ReceiptData)
	if err != nil {
		return &dto.VerifyReceiptResponse{
			Success: false,
			Message: fmt.Sprintf("Verification failed: %v", err),
		}
	}

	// Create receipt record
	receipt := &models.Receipt{
		UserID:        req.UserID,
		TransactionID: verifyResult.TransactionID,
		ProductID:     verifyResult.ProductID,
		Platform:      models.PlatformApple,
		Status:        verifyResult.Status,
		ReceiptData:   sql.NullString{String: req.ReceiptData, Valid: true},
		VerificationResponse: sql.NullString{String: verifyResult.RawResponse, Valid: true},
	}

	if verifyResult.PurchaseDate != nil {
		receipt.PurchaseDate = sql.NullTime{Time: *verifyResult.PurchaseDate, Valid: true}
	}
	if verifyResult.ExpirationDate != nil {
		receipt.ExpirationDate = sql.NullTime{Time: *verifyResult.ExpirationDate, Valid: true}
	}

	if err := s.receiptRepo.Create(receipt); err != nil {
		log.Printf("Failed to save receipt: %v", err)
	}

	// Handle subscription
	if verifyResult.IsSubscription && verifyResult.Valid {
		s.updateSubscription(req.UserID, verifyResult.ProductID, models.PlatformApple,
			verifyResult.PurchaseDate, verifyResult.ExpirationDate, verifyResult.AutoRenewing)
	}

	return &dto.VerifyReceiptResponse{
		Success:        verifyResult.Valid,
		Message:        s.getStatusMessage(verifyResult.Status),
		ReceiptID:      receipt.ID,
		TransactionID:  verifyResult.TransactionID,
		ProductID:      verifyResult.ProductID,
		Status:         string(verifyResult.Status),
		PurchaseDate:   verifyResult.PurchaseDate,
		ExpiresDate:    verifyResult.ExpirationDate,
		IsSubscription: verifyResult.IsSubscription,
		AutoRenewing:   verifyResult.AutoRenewing,
	}
}

func (s *ReceiptService) verifyGoogleReceipt(req *dto.VerifyReceiptRequest) *dto.VerifyReceiptResponse {
	var verifyResult *GoogleVerificationResult
	var err error

	packageName := req.PackageName
	if packageName == "" {
		packageName = s.googleVerification.config.PackageName
	}

	// Determine if this is a subscription or product purchase
	if req.SubscriptionID != "" {
		verifyResult, err = s.googleVerification.VerifySubscription(packageName, req.SubscriptionID, req.ReceiptData)
	} else {
		verifyResult, err = s.googleVerification.VerifyProduct(packageName, req.ProductID, req.ReceiptData)
	}

	if err != nil {
		return &dto.VerifyReceiptResponse{
			Success: false,
			Message: fmt.Sprintf("Verification failed: %v", err),
		}
	}

	if verifyResult.Error != "" {
		return &dto.VerifyReceiptResponse{
			Success: false,
			Message: verifyResult.Error,
		}
	}

	// Create receipt record
	receipt := &models.Receipt{
		UserID:        req.UserID,
		TransactionID: verifyResult.TransactionID,
		ProductID:     verifyResult.ProductID,
		Platform:      models.PlatformGoogle,
		Status:        verifyResult.Status,
		ReceiptData:   sql.NullString{String: req.ReceiptData, Valid: true},
		VerificationResponse: sql.NullString{String: verifyResult.RawResponse, Valid: true},
	}

	if verifyResult.PurchaseDate != nil {
		receipt.PurchaseDate = sql.NullTime{Time: *verifyResult.PurchaseDate, Valid: true}
	}
	if verifyResult.ExpirationDate != nil {
		receipt.ExpirationDate = sql.NullTime{Time: *verifyResult.ExpirationDate, Valid: true}
	}

	if err := s.receiptRepo.Create(receipt); err != nil {
		log.Printf("Failed to save receipt: %v", err)
	}

	// Handle subscription
	if verifyResult.IsSubscription && verifyResult.Valid {
		s.updateSubscription(req.UserID, verifyResult.ProductID, models.PlatformGoogle,
			verifyResult.PurchaseDate, verifyResult.ExpirationDate, verifyResult.AutoRenewing)
	}

	return &dto.VerifyReceiptResponse{
		Success:        verifyResult.Valid,
		Message:        s.getStatusMessage(verifyResult.Status),
		ReceiptID:      receipt.ID,
		TransactionID:  verifyResult.TransactionID,
		ProductID:      verifyResult.ProductID,
		Status:         string(verifyResult.Status),
		PurchaseDate:   verifyResult.PurchaseDate,
		ExpiresDate:    verifyResult.ExpirationDate,
		IsSubscription: verifyResult.IsSubscription,
		AutoRenewing:   verifyResult.AutoRenewing,
	}
}

func (s *ReceiptService) updateSubscription(userID, productID string, platform models.Platform,
	startDate, expirationDate *time.Time, autoRenewing bool) {

	// Find existing subscription
	existing, err := s.subscriptionRepo.FindByUserIDAndProductID(userID, productID)
	if err != nil {
		log.Printf("Error finding subscription: %v", err)
		return
	}

	status := models.SubscriptionStatusActive
	if expirationDate != nil && expirationDate.Before(time.Now()) {
		status = models.SubscriptionStatusExpired
	}

	if existing != nil {
		// Update existing
		existing.Status = status
		if expirationDate != nil {
			existing.ExpirationDate = sql.NullTime{Time: *expirationDate, Valid: true}
		}
		existing.AutoRenewing = autoRenewing
		if err := s.subscriptionRepo.Update(existing); err != nil {
			log.Printf("Error updating subscription: %v", err)
		}
	} else {
		// Create new
		sub := &models.Subscription{
			UserID:       userID,
			ProductID:    productID,
			Platform:     platform,
			Status:       status,
			AutoRenewing: autoRenewing,
		}
		if startDate != nil {
			sub.StartDate = sql.NullTime{Time: *startDate, Valid: true}
		}
		if expirationDate != nil {
			sub.ExpirationDate = sql.NullTime{Time: *expirationDate, Valid: true}
		}
		if err := s.subscriptionRepo.Create(sub); err != nil {
			log.Printf("Error creating subscription: %v", err)
		}
	}
}

func (s *ReceiptService) getStatusMessage(status models.ReceiptStatus) string {
	switch status {
	case models.ReceiptStatusValid:
		return "Receipt verified successfully"
	case models.ReceiptStatusInvalid:
		return "Receipt is invalid"
	case models.ReceiptStatusExpired:
		return "Receipt is expired"
	case models.ReceiptStatusRefunded:
		return "Purchase has been refunded"
	case models.ReceiptStatusPending:
		return "Payment is pending"
	default:
		return "Unknown status"
	}
}

func (s *ReceiptService) GetAllReceipts(page, size int, sortBy, sortDir string) (*dto.PagedResponse, error) {
	receipts, total, err := s.receiptRepo.FindAll(page, size, sortBy, sortDir)
	if err != nil {
		return nil, err
	}

	var responses []models.ReceiptResponse
	for _, r := range receipts {
		responses = append(responses, r.ToResponse())
	}

	result := dto.NewPagedResponse(responses, total, page, size)
	return &result, nil
}

func (s *ReceiptService) GetReceiptsByUserID(userID string) ([]models.ReceiptResponse, error) {
	receipts, err := s.receiptRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	var responses []models.ReceiptResponse
	for _, r := range receipts {
		responses = append(responses, r.ToResponse())
	}

	return responses, nil
}

func (s *ReceiptService) GetReceiptsByPlatform(platform string, page, size int, sortBy, sortDir string) (*dto.PagedResponse, error) {
	receipts, total, err := s.receiptRepo.FindByPlatform(models.Platform(platform), page, size, sortBy, sortDir)
	if err != nil {
		return nil, err
	}

	var responses []models.ReceiptResponse
	for _, r := range receipts {
		responses = append(responses, r.ToResponse())
	}

	result := dto.NewPagedResponse(responses, total, page, size)
	return &result, nil
}
