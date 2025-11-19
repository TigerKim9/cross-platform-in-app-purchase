package dto

type VerifyReceiptRequest struct {
	UserID         string `json:"userId" binding:"required"`
	ReceiptData    string `json:"receiptData" binding:"required"`
	Platform       string `json:"platform" binding:"required,oneof=APPLE GOOGLE"`
	ProductID      string `json:"productId,omitempty"`
	PackageName    string `json:"packageName,omitempty"`
	SubscriptionID string `json:"subscriptionId,omitempty"`
}

type PaginationRequest struct {
	Page    int    `form:"page" binding:"min=0"`
	Size    int    `form:"size" binding:"min=1,max=100"`
	SortBy  string `form:"sortBy"`
	SortDir string `form:"sortDir" binding:"omitempty,oneof=asc desc ASC DESC"`
}

func (p *PaginationRequest) SetDefaults() {
	if p.Size == 0 {
		p.Size = 20
	}
	if p.SortBy == "" {
		p.SortBy = "created_at"
	}
	if p.SortDir == "" {
		p.SortDir = "desc"
	}
}
