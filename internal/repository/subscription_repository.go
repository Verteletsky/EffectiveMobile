package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"subscriptions-service/internal/database"
	"subscriptions-service/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

type SubscriptionRepository struct {
	db  *database.DB
	log *zap.Logger
}

func NewSubscriptionRepository(db *database.DB, log *zap.Logger) *SubscriptionRepository {
	return &SubscriptionRepository{
		db:  db,
		log: log,
	}
}

// ParseMonthYear парсит строку формата "MM-YYYY" в time.Time
func parseMonthYear(dateStr string) (time.Time, error) {
	layout := "01-2006"
	return time.Parse(layout, dateStr)
}

func (r *SubscriptionRepository) Create(ctx context.Context, req *model.CreateSubscriptionRequest) (
	*model.Subscription,
	error,
) {
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid user_id: %w", err)
	}

	startDate, err := parseMonthYear(req.StartDate)
	if err != nil {
		return nil, fmt.Errorf("invalid start_date format: %w", err)
	}
	// Устанавливаем первое число месяца
	startDate = time.Date(startDate.Year(), startDate.Month(), 1, 0, 0, 0, 0, time.UTC)

	var endDate *time.Time
	if req.EndDate != "" {
		ed, err := parseMonthYear(req.EndDate)
		if err != nil {
			return nil, fmt.Errorf("invalid end_date format: %w", err)
		}
		// Устанавливаем последнее число месяца
		lastDay := time.Date(ed.Year(), ed.Month()+1, 0, 0, 0, 0, 0, time.UTC)
		endDate = &lastDay
	}

	subscription := &model.Subscription{
		ID:          uuid.New(),
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      userID,
		StartDate:   startDate,
		EndDate:     endDate,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	query := `INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date, created_at, updated_at)
			  VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			  RETURNING id, service_name, price, user_id, start_date, end_date, created_at, updated_at`

	err = r.db.Pool.QueryRow(
		ctx, query,
		subscription.ID,
		subscription.ServiceName,
		subscription.Price,
		subscription.UserID,
		subscription.StartDate,
		subscription.EndDate,
		subscription.CreatedAt,
		subscription.UpdatedAt,
	).Scan(
		&subscription.ID,
		&subscription.ServiceName,
		&subscription.Price,
		&subscription.UserID,
		&subscription.StartDate,
		&subscription.EndDate,
		&subscription.CreatedAt,
		&subscription.UpdatedAt,
	)
	if err != nil {
		r.log.Error("Failed to create subscription", zap.Error(err))
		return nil, fmt.Errorf("failed to create subscription: %w", err)
	}

	r.log.Info("Subscription created", zap.String("id", subscription.ID.String()))
	return subscription, nil
}

func (r *SubscriptionRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
	var subscription model.Subscription

	query := `SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
			  FROM subscriptions WHERE id = $1`

	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&subscription.ID,
		&subscription.ServiceName,
		&subscription.Price,
		&subscription.UserID,
		&subscription.StartDate,
		&subscription.EndDate,
		&subscription.CreatedAt,
		&subscription.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("subscription not found")
	}
	if err != nil {
		r.log.Error("Failed to get subscription", zap.Error(err), zap.String("id", id.String()))
		return nil, fmt.Errorf("failed to get subscription: %w", err)
	}

	return &subscription, nil
}

func (r *SubscriptionRepository) Update(
	ctx context.Context,
	id uuid.UUID,
	req *model.UpdateSubscriptionRequest,
) (*model.Subscription, error) {
	// Сначала получаем текущую запись
	current, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Обновляем поля если они переданы
	if req.ServiceName != nil {
		current.ServiceName = *req.ServiceName
	}
	if req.Price != nil {
		current.Price = *req.Price
	}
	if req.StartDate != nil && *req.StartDate != "" {
		startDate, err := parseMonthYear(*req.StartDate)
		if err != nil {
			return nil, fmt.Errorf("invalid start_date format: %w", err)
		}
		current.StartDate = time.Date(startDate.Year(), startDate.Month(), 1, 0, 0, 0, 0, time.UTC)
	}
	if req.EndDate != nil {
		if *req.EndDate == "" {
			current.EndDate = nil
		} else {
			ed, err := parseMonthYear(*req.EndDate)
			if err != nil {
				return nil, fmt.Errorf("invalid end_date format: %w", err)
			}
			lastDay := time.Date(ed.Year(), ed.Month()+1, 0, 0, 0, 0, 0, time.UTC)
			current.EndDate = &lastDay
		}
	}

	current.UpdatedAt = time.Now()

	query := `UPDATE subscriptions 
			  SET service_name = $1, price = $2, start_date = $3, end_date = $4, updated_at = $5
			  WHERE id = $6
			  RETURNING id, service_name, price, user_id, start_date, end_date, created_at, updated_at`

	err = r.db.Pool.QueryRow(
		ctx, query,
		current.ServiceName,
		current.Price,
		current.StartDate,
		current.EndDate,
		current.UpdatedAt,
		id,
	).Scan(
		&current.ID,
		&current.ServiceName,
		&current.Price,
		&current.UserID,
		&current.StartDate,
		&current.EndDate,
		&current.CreatedAt,
		&current.UpdatedAt,
	)
	if err != nil {
		r.log.Error("Failed to update subscription", zap.Error(err), zap.String("id", id.String()))
		return nil, fmt.Errorf("failed to update subscription: %w", err)
	}

	r.log.Info("Subscription updated", zap.String("id", id.String()))
	return current, nil
}

func (r *SubscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM subscriptions WHERE id = $1`
	result, err := r.db.Pool.Exec(ctx, query, id)
	if err != nil {
		r.log.Error("Failed to delete subscription", zap.Error(err), zap.String("id", id.String()))
		return fmt.Errorf("failed to delete subscription: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("subscription not found")
	}

	r.log.Info("Subscription deleted", zap.String("id", id.String()))
	return nil
}

func (r *SubscriptionRepository) List(ctx context.Context, page, pageSize int) ([]model.Subscription, int, error) {
	offset := (page - 1) * pageSize

	// Получаем общее количество
	var total int
	countQuery := `SELECT COUNT(*) FROM subscriptions`
	err := r.db.Pool.QueryRow(ctx, countQuery).Scan(&total)
	if err != nil {
		r.log.Error("Failed to count subscriptions", zap.Error(err))
		return nil, 0, fmt.Errorf("failed to count subscriptions: %w", err)
	}

	// Получаем список
	query := `SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
			  FROM subscriptions
			  ORDER BY created_at DESC
			  LIMIT $1 OFFSET $2`

	rows, err := r.db.Pool.Query(ctx, query, pageSize, offset)
	if err != nil {
		r.log.Error("Failed to list subscriptions", zap.Error(err))
		return nil, 0, fmt.Errorf("failed to list subscriptions: %w", err)
	}
	defer rows.Close()

	var subscriptions []model.Subscription
	for rows.Next() {
		var s model.Subscription
		if err := rows.Scan(
			&s.ID,
			&s.ServiceName,
			&s.Price,
			&s.UserID,
			&s.StartDate,
			&s.EndDate,
			&s.CreatedAt,
			&s.UpdatedAt,
		); err != nil {
			r.log.Error("Failed to scan subscription", zap.Error(err))
			return nil, 0, fmt.Errorf("failed to scan subscription: %w", err)
		}
		subscriptions = append(subscriptions, s)
	}

	return subscriptions, total, nil
}

func (r *SubscriptionRepository) CalculateCost(ctx context.Context, req *model.CalculateCostRequest) (int, error) {
	startDate, err := parseMonthYear(req.StartDate)
	if err != nil {
		return 0, fmt.Errorf("invalid start_date format: %w", err)
	}
	startDate = time.Date(startDate.Year(), startDate.Month(), 1, 0, 0, 0, 0, time.UTC)

	endDate, err := parseMonthYear(req.EndDate)
	if err != nil {
		return 0, fmt.Errorf("invalid end_date format: %w", err)
	}
	lastDay := time.Date(endDate.Year(), endDate.Month()+1, 0, 23, 59, 59, 999999999, time.UTC)

	// Используем оптимизированный запрос с индексами
	var query string
	var args []interface{}

	// Строим запрос в зависимости от фильтров
	if req.UserID != "" && req.ServiceName != "" {
		userID, err := uuid.Parse(req.UserID)
		if err != nil {
			return 0, fmt.Errorf("invalid user_id: %w", err)
		}
		query = `SELECT COALESCE(SUM(price), 0) FROM subscriptions
				 WHERE (start_date <= $1 AND (end_date IS NULL OR end_date >= $2))
				 AND user_id = $3 AND service_name = $4`
		args = []interface{}{lastDay, startDate, userID, req.ServiceName}
	} else if req.UserID != "" {
		userID, err := uuid.Parse(req.UserID)
		if err != nil {
			return 0, fmt.Errorf("invalid user_id: %w", err)
		}
		query = `SELECT COALESCE(SUM(price), 0) FROM subscriptions
				 WHERE (start_date <= $1 AND (end_date IS NULL OR end_date >= $2))
				 AND user_id = $3`
		args = []interface{}{lastDay, startDate, userID}
	} else if req.ServiceName != "" {
		query = `SELECT COALESCE(SUM(price), 0) FROM subscriptions
				 WHERE (start_date <= $1 AND (end_date IS NULL OR end_date >= $2))
				 AND service_name = $3`
		args = []interface{}{lastDay, startDate, req.ServiceName}
	} else {
		query = `SELECT COALESCE(SUM(price), 0) FROM subscriptions
				 WHERE (start_date <= $1 AND (end_date IS NULL OR end_date >= $2))`
		args = []interface{}{lastDay, startDate}
	}

	var totalCost int
	err = r.db.Pool.QueryRow(ctx, query, args...).Scan(&totalCost)
	if err != nil {
		r.log.Error("Failed to calculate cost", zap.Error(err))
		return 0, fmt.Errorf("failed to calculate cost: %w", err)
	}

	return totalCost, nil
}
