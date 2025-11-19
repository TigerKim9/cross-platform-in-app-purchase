package dto

import "time"

type VerifyReceiptResponse struct {
	Success       bool       `json:"success"`
	Message       string     `json:"message"`
	ReceiptID     int64      `json:"receiptId,omitempty"`
	TransactionID string     `json:"transactionId,omitempty"`
	ProductID     string     `json:"productId,omitempty"`
	Status        string     `json:"status,omitempty"`
	PurchaseDate  *time.Time `json:"purchaseDate,omitempty"`
	ExpiresDate   *time.Time `json:"expiresDate,omitempty"`
	IsSubscription bool      `json:"isSubscription"`
	AutoRenewing  bool       `json:"autoRenewing"`
}

type PagedResponse struct {
	Content       interface{} `json:"content"`
	TotalElements int64       `json:"totalElements"`
	TotalPages    int         `json:"totalPages"`
	Size          int         `json:"size"`
	Number        int         `json:"number"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func NewPagedResponse(content interface{}, totalElements int64, page, size int) PagedResponse {
	totalPages := int(totalElements) / size
	if int(totalElements)%size > 0 {
		totalPages++
	}

	return PagedResponse{
		Content:       content,
		TotalElements: totalElements,
		TotalPages:    totalPages,
		Size:          size,
		Number:        page,
	}
}
