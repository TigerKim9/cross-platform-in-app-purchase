package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/iap/go-backend/models"
)

type ReceiptRepository struct {
	db *sql.DB
}

func NewReceiptRepository(db *sql.DB) *ReceiptRepository {
	return &ReceiptRepository{db: db}
}

func (r *ReceiptRepository) Create(receipt *models.Receipt) error {
	query := `
		INSERT INTO receipts (user_id, transaction_id, product_id, platform, status,
			receipt_data, verification_response, purchase_date, expiration_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW(), NOW())
		RETURNING id, created_at, updated_at`

	return r.db.QueryRow(
		query,
		receipt.UserID,
		receipt.TransactionID,
		receipt.ProductID,
		receipt.Platform,
		receipt.Status,
		receipt.ReceiptData,
		receipt.VerificationResponse,
		receipt.PurchaseDate,
		receipt.ExpirationDate,
	).Scan(&receipt.ID, &receipt.CreatedAt, &receipt.UpdatedAt)
}

func (r *ReceiptRepository) FindAll(page, size int, sortBy, sortDir string) ([]models.Receipt, int64, error) {
	// Validate sort column
	validColumns := map[string]bool{
		"id": true, "user_id": true, "transaction_id": true, "product_id": true,
		"platform": true, "status": true, "purchase_date": true, "created_at": true, "updated_at": true,
	}
	if !validColumns[sortBy] {
		sortBy = "created_at"
	}

	sortDir = strings.ToUpper(sortDir)
	if sortDir != "ASC" && sortDir != "DESC" {
		sortDir = "DESC"
	}

	// Count total
	var total int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM receipts").Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Fetch page
	offset := page * size
	query := fmt.Sprintf(`
		SELECT id, user_id, transaction_id, product_id, platform, status,
			receipt_data, verification_response, purchase_date, expiration_date, created_at, updated_at
		FROM receipts
		ORDER BY %s %s
		LIMIT $1 OFFSET $2`, sortBy, sortDir)

	rows, err := r.db.Query(query, size, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var receipts []models.Receipt
	for rows.Next() {
		var receipt models.Receipt
		err := rows.Scan(
			&receipt.ID, &receipt.UserID, &receipt.TransactionID, &receipt.ProductID,
			&receipt.Platform, &receipt.Status, &receipt.ReceiptData, &receipt.VerificationResponse,
			&receipt.PurchaseDate, &receipt.ExpirationDate, &receipt.CreatedAt, &receipt.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		receipts = append(receipts, receipt)
	}

	return receipts, total, nil
}

func (r *ReceiptRepository) FindByUserID(userID string) ([]models.Receipt, error) {
	query := `
		SELECT id, user_id, transaction_id, product_id, platform, status,
			receipt_data, verification_response, purchase_date, expiration_date, created_at, updated_at
		FROM receipts
		WHERE user_id = $1
		ORDER BY created_at DESC`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var receipts []models.Receipt
	for rows.Next() {
		var receipt models.Receipt
		err := rows.Scan(
			&receipt.ID, &receipt.UserID, &receipt.TransactionID, &receipt.ProductID,
			&receipt.Platform, &receipt.Status, &receipt.ReceiptData, &receipt.VerificationResponse,
			&receipt.PurchaseDate, &receipt.ExpirationDate, &receipt.CreatedAt, &receipt.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		receipts = append(receipts, receipt)
	}

	return receipts, nil
}

func (r *ReceiptRepository) FindByPlatform(platform models.Platform, page, size int, sortBy, sortDir string) ([]models.Receipt, int64, error) {
	// Validate sort column
	validColumns := map[string]bool{
		"id": true, "user_id": true, "transaction_id": true, "product_id": true,
		"platform": true, "status": true, "purchase_date": true, "created_at": true, "updated_at": true,
	}
	if !validColumns[sortBy] {
		sortBy = "created_at"
	}

	sortDir = strings.ToUpper(sortDir)
	if sortDir != "ASC" && sortDir != "DESC" {
		sortDir = "DESC"
	}

	// Count total
	var total int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM receipts WHERE platform = $1", platform).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Fetch page
	offset := page * size
	query := fmt.Sprintf(`
		SELECT id, user_id, transaction_id, product_id, platform, status,
			receipt_data, verification_response, purchase_date, expiration_date, created_at, updated_at
		FROM receipts
		WHERE platform = $1
		ORDER BY %s %s
		LIMIT $2 OFFSET $3`, sortBy, sortDir)

	rows, err := r.db.Query(query, platform, size, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var receipts []models.Receipt
	for rows.Next() {
		var receipt models.Receipt
		err := rows.Scan(
			&receipt.ID, &receipt.UserID, &receipt.TransactionID, &receipt.ProductID,
			&receipt.Platform, &receipt.Status, &receipt.ReceiptData, &receipt.VerificationResponse,
			&receipt.PurchaseDate, &receipt.ExpirationDate, &receipt.CreatedAt, &receipt.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		receipts = append(receipts, receipt)
	}

	return receipts, total, nil
}
