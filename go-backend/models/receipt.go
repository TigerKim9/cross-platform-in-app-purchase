package models

import (
	"database/sql"
	"time"
)

type Platform string

const (
	PlatformApple  Platform = "APPLE"
	PlatformGoogle Platform = "GOOGLE"
)

type ReceiptStatus string

const (
	ReceiptStatusPending  ReceiptStatus = "PENDING"
	ReceiptStatusValid    ReceiptStatus = "VALID"
	ReceiptStatusInvalid  ReceiptStatus = "INVALID"
	ReceiptStatusExpired  ReceiptStatus = "EXPIRED"
	ReceiptStatusRefunded ReceiptStatus = "REFUNDED"
)

type Receipt struct {
	ID                   int64          `json:"id"`
	UserID               string         `json:"userId"`
	TransactionID        string         `json:"transactionId"`
	ProductID            string         `json:"productId"`
	Platform             Platform       `json:"platform"`
	Status               ReceiptStatus  `json:"status"`
	ReceiptData          sql.NullString `json:"-"`
	VerificationResponse sql.NullString `json:"-"`
	PurchaseDate         sql.NullTime   `json:"purchaseDate"`
	ExpirationDate       sql.NullTime   `json:"expirationDate"`
	CreatedAt            time.Time      `json:"createdAt"`
	UpdatedAt            time.Time      `json:"updatedAt"`
}

type ReceiptResponse struct {
	ID                   int64         `json:"id"`
	UserID               string        `json:"userId"`
	TransactionID        string        `json:"transactionId"`
	ProductID            string        `json:"productId"`
	Platform             Platform      `json:"platform"`
	Status               ReceiptStatus `json:"status"`
	PurchaseDate         *time.Time    `json:"purchaseDate,omitempty"`
	ExpirationDate       *time.Time    `json:"expirationDate,omitempty"`
	VerificationResponse string        `json:"verificationResponse,omitempty"`
	CreatedAt            time.Time     `json:"createdAt"`
	UpdatedAt            time.Time     `json:"updatedAt"`
}

func (r *Receipt) ToResponse() ReceiptResponse {
	resp := ReceiptResponse{
		ID:            r.ID,
		UserID:        r.UserID,
		TransactionID: r.TransactionID,
		ProductID:     r.ProductID,
		Platform:      r.Platform,
		Status:        r.Status,
		CreatedAt:     r.CreatedAt,
		UpdatedAt:     r.UpdatedAt,
	}

	if r.PurchaseDate.Valid {
		resp.PurchaseDate = &r.PurchaseDate.Time
	}
	if r.ExpirationDate.Valid {
		resp.ExpirationDate = &r.ExpirationDate.Time
	}
	if r.VerificationResponse.Valid {
		resp.VerificationResponse = r.VerificationResponse.String
	}

	return resp
}
