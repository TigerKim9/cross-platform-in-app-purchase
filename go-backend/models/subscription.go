package models

import (
	"database/sql"
	"time"
)

type SubscriptionStatus string

const (
	SubscriptionStatusActive       SubscriptionStatus = "ACTIVE"
	SubscriptionStatusExpired      SubscriptionStatus = "EXPIRED"
	SubscriptionStatusCancelled    SubscriptionStatus = "CANCELLED"
	SubscriptionStatusGracePeriod  SubscriptionStatus = "GRACE_PERIOD"
	SubscriptionStatusBillingRetry SubscriptionStatus = "BILLING_RETRY"
)

type Subscription struct {
	ID             int64              `json:"id"`
	UserID         string             `json:"userId"`
	ProductID      string             `json:"productId"`
	Platform       Platform           `json:"platform"`
	Status         SubscriptionStatus `json:"status"`
	StartDate      sql.NullTime       `json:"startDate"`
	ExpirationDate sql.NullTime       `json:"expirationDate"`
	CancelledDate  sql.NullTime       `json:"cancelledDate"`
	AutoRenewing   bool               `json:"autoRenewing"`
	CreatedAt      time.Time          `json:"createdAt"`
	UpdatedAt      time.Time          `json:"updatedAt"`
}

type SubscriptionResponse struct {
	ID             int64              `json:"id"`
	UserID         string             `json:"userId"`
	ProductID      string             `json:"productId"`
	Platform       Platform           `json:"platform"`
	Status         SubscriptionStatus `json:"status"`
	StartDate      *time.Time         `json:"startDate,omitempty"`
	ExpirationDate *time.Time         `json:"expirationDate,omitempty"`
	CancelledDate  *time.Time         `json:"cancelledDate,omitempty"`
	AutoRenewing   bool               `json:"autoRenewing"`
	CreatedAt      time.Time          `json:"createdAt"`
	UpdatedAt      time.Time          `json:"updatedAt"`
}

func (s *Subscription) ToResponse() SubscriptionResponse {
	resp := SubscriptionResponse{
		ID:           s.ID,
		UserID:       s.UserID,
		ProductID:    s.ProductID,
		Platform:     s.Platform,
		Status:       s.Status,
		AutoRenewing: s.AutoRenewing,
		CreatedAt:    s.CreatedAt,
		UpdatedAt:    s.UpdatedAt,
	}

	if s.StartDate.Valid {
		resp.StartDate = &s.StartDate.Time
	}
	if s.ExpirationDate.Valid {
		resp.ExpirationDate = &s.ExpirationDate.Time
	}
	if s.CancelledDate.Valid {
		resp.CancelledDate = &s.CancelledDate.Time
	}

	return resp
}
