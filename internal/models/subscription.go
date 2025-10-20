package models

import (
	"time"

	"github.com/google/uuid"
)

// Subscription представляет подписку пользователя
type Subscription struct {
	ID          int       `json:"id" db:"id"`
	ServiceName string    `json:"service_name" db:"service_name"`
	Price       int       `json:"price" db:"price"`
	UserID      uuid.UUID `json:"user_id" db:"user_id"`
	StartDate   string    `json:"start_date" db:"start_date"`       // формат "MM-YYYY"
	EndDate     *string   `json:"end_date,omitempty" db:"end_date"` // формат "MM-YYYY", может быть null
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// CreateSubscriptionRequest представляет запрос на создание подписки
type CreateSubscriptionRequest struct {
	ServiceName string    `json:"service_name" binding:"required"`
	Price       int       `json:"price" binding:"required,min=1"`
	UserID      uuid.UUID `json:"user_id" binding:"required"`
	StartDate   string    `json:"start_date" binding:"required"`
	EndDate     *string   `json:"end_date,omitempty"`
}

// UpdateSubscriptionRequest представляет запрос на обновление подписки
type UpdateSubscriptionRequest struct {
	ServiceName *string    `json:"service_name,omitempty"`
	Price       *int       `json:"price,omitempty"`
	UserID      *uuid.UUID `json:"user_id,omitempty"`
	StartDate   *string    `json:"start_date,omitempty"`
	EndDate     *string    `json:"end_date,omitempty"`
}

// TotalCostRequest представляет запрос для расчета общей стоимости
type TotalCostRequest struct {
	UserID      *uuid.UUID `json:"user_id,omitempty" form:"user_id"`
	ServiceName *string    `json:"service_name,omitempty" form:"service_name"`
	StartPeriod *string    `json:"start_period,omitempty" form:"start_period"` // формат "MM-YYYY"
	EndPeriod   *string    `json:"end_period,omitempty" form:"end_period"`     // формат "MM-YYYY"
}

// TotalCostResponse представляет ответ с общей стоимостью
type TotalCostResponse struct {
	TotalCost int `json:"total_cost"`
	Count     int `json:"count"`
}
