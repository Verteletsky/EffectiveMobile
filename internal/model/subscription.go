package model

import (
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	ServiceName string     `json:"service_name" db:"service_name"`
	Price       int        `json:"price" db:"price"` // в рублях
	UserID      uuid.UUID  `json:"user_id" db:"user_id"`
	StartDate   time.Time  `json:"start_date" db:"start_date"`       // первый день месяца
	EndDate     *time.Time `json:"end_date,omitempty" db:"end_date"` // опционально
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

type CreateSubscriptionRequest struct {
	ServiceName string `json:"service_name" binding:"required"`
	Price       int    `json:"price" binding:"required,min=1"`
	UserID      string `json:"user_id" binding:"required,uuid"`
	StartDate   string `json:"start_date" binding:"required"` // формат "MM-YYYY"
	EndDate     string `json:"end_date,omitempty"`            // формат "MM-YYYY"
}

type UpdateSubscriptionRequest struct {
	ServiceName *string `json:"service_name,omitempty"`
	Price       *int    `json:"price,omitempty"`
	StartDate   *string `json:"start_date,omitempty"` // формат "MM-YYYY"
	EndDate     *string `json:"end_date,omitempty"`   // формат "MM-YYYY", пустая строка = null
}

type SubscriptionListResponse struct {
	Subscriptions []Subscription `json:"subscriptions"`
	Total         int            `json:"total"`
	Page          int            `json:"page"`
	PageSize      int            `json:"page_size"`
}

type CalculateCostRequest struct {
	StartDate   string `json:"start_date" binding:"required"` // формат "MM-YYYY"
	EndDate     string `json:"end_date" binding:"required"`   // формат "MM-YYYY"
	UserID      string `json:"user_id,omitempty"`             // опциональная фильтрация
	ServiceName string `json:"service_name,omitempty"`        // опциональная фильтрация
}

type CalculateCostResponse struct {
	TotalCost int `json:"total_cost"`
}
