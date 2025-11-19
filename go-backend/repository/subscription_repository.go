package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/iap/go-backend/models"
)

type SubscriptionRepository struct {
	db *sql.DB
}

func NewSubscriptionRepository(db *sql.DB) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

func (r *SubscriptionRepository) Create(sub *models.Subscription) error {
	query := `
		INSERT INTO subscriptions (user_id, product_id, platform, status,
			start_date, expiration_date, cancelled_date, auto_renewing, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW())
		RETURNING id, created_at, updated_at`

	return r.db.QueryRow(
		query,
		sub.UserID,
		sub.ProductID,
		sub.Platform,
		sub.Status,
		sub.StartDate,
		sub.ExpirationDate,
		sub.CancelledDate,
		sub.AutoRenewing,
	).Scan(&sub.ID, &sub.CreatedAt, &sub.UpdatedAt)
}

func (r *SubscriptionRepository) Update(sub *models.Subscription) error {
	query := `
		UPDATE subscriptions
		SET status = $1, expiration_date = $2, cancelled_date = $3, auto_renewing = $4, updated_at = NOW()
		WHERE id = $5
		RETURNING updated_at`

	return r.db.QueryRow(
		query,
		sub.Status,
		sub.ExpirationDate,
		sub.CancelledDate,
		sub.AutoRenewing,
		sub.ID,
	).Scan(&sub.UpdatedAt)
}

func (r *SubscriptionRepository) FindByUserIDAndProductID(userID, productID string) (*models.Subscription, error) {
	query := `
		SELECT id, user_id, product_id, platform, status,
			start_date, expiration_date, cancelled_date, auto_renewing, created_at, updated_at
		FROM subscriptions
		WHERE user_id = $1 AND product_id = $2
		ORDER BY created_at DESC
		LIMIT 1`

	var sub models.Subscription
	err := r.db.QueryRow(query, userID, productID).Scan(
		&sub.ID, &sub.UserID, &sub.ProductID, &sub.Platform, &sub.Status,
		&sub.StartDate, &sub.ExpirationDate, &sub.CancelledDate, &sub.AutoRenewing,
		&sub.CreatedAt, &sub.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

func (r *SubscriptionRepository) FindAll(page, size int, sortBy, sortDir string) ([]models.Subscription, int64, error) {
	// Validate sort column
	validColumns := map[string]bool{
		"id": true, "user_id": true, "product_id": true, "platform": true,
		"status": true, "start_date": true, "expiration_date": true, "created_at": true, "updated_at": true,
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
	err := r.db.QueryRow("SELECT COUNT(*) FROM subscriptions").Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Fetch page
	offset := page * size
	query := fmt.Sprintf(`
		SELECT id, user_id, product_id, platform, status,
			start_date, expiration_date, cancelled_date, auto_renewing, created_at, updated_at
		FROM subscriptions
		ORDER BY %s %s
		LIMIT $1 OFFSET $2`, sortBy, sortDir)

	rows, err := r.db.Query(query, size, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var subs []models.Subscription
	for rows.Next() {
		var sub models.Subscription
		err := rows.Scan(
			&sub.ID, &sub.UserID, &sub.ProductID, &sub.Platform, &sub.Status,
			&sub.StartDate, &sub.ExpirationDate, &sub.CancelledDate, &sub.AutoRenewing,
			&sub.CreatedAt, &sub.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		subs = append(subs, sub)
	}

	return subs, total, nil
}

func (r *SubscriptionRepository) FindByUserID(userID string) ([]models.Subscription, error) {
	query := `
		SELECT id, user_id, product_id, platform, status,
			start_date, expiration_date, cancelled_date, auto_renewing, created_at, updated_at
		FROM subscriptions
		WHERE user_id = $1
		ORDER BY created_at DESC`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []models.Subscription
	for rows.Next() {
		var sub models.Subscription
		err := rows.Scan(
			&sub.ID, &sub.UserID, &sub.ProductID, &sub.Platform, &sub.Status,
			&sub.StartDate, &sub.ExpirationDate, &sub.CancelledDate, &sub.AutoRenewing,
			&sub.CreatedAt, &sub.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		subs = append(subs, sub)
	}

	return subs, nil
}

func (r *SubscriptionRepository) FindByStatus(status models.SubscriptionStatus, page, size int, sortBy, sortDir string) ([]models.Subscription, int64, error) {
	// Validate sort column
	validColumns := map[string]bool{
		"id": true, "user_id": true, "product_id": true, "platform": true,
		"status": true, "start_date": true, "expiration_date": true, "created_at": true, "updated_at": true,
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
	err := r.db.QueryRow("SELECT COUNT(*) FROM subscriptions WHERE status = $1", status).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Fetch page
	offset := page * size
	query := fmt.Sprintf(`
		SELECT id, user_id, product_id, platform, status,
			start_date, expiration_date, cancelled_date, auto_renewing, created_at, updated_at
		FROM subscriptions
		WHERE status = $1
		ORDER BY %s %s
		LIMIT $2 OFFSET $3`, sortBy, sortDir)

	rows, err := r.db.Query(query, status, size, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var subs []models.Subscription
	for rows.Next() {
		var sub models.Subscription
		err := rows.Scan(
			&sub.ID, &sub.UserID, &sub.ProductID, &sub.Platform, &sub.Status,
			&sub.StartDate, &sub.ExpirationDate, &sub.CancelledDate, &sub.AutoRenewing,
			&sub.CreatedAt, &sub.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		subs = append(subs, sub)
	}

	return subs, total, nil
}
