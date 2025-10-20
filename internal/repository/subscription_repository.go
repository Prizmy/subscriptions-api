package repository

import (
	"database/sql"
	"fmt"
	"log"
	"subscriptions/internal/models"

	"github.com/google/uuid"
)

type SubscriptionRepository interface {
	Create(subscription *models.Subscription) error
	GetByID(id int) (*models.Subscription, error)
	GetAll(limit, offset int) ([]*models.Subscription, error)
	Update(id int, subscription *models.Subscription) error
	Delete(id int) error
	GetTotalCost(userID *uuid.UUID, serviceName *string, startPeriod, endPeriod *string) (int, int, error)
}

type subscriptionRepository struct {
	db *sql.DB
}

func NewSubscriptionRepository(db *sql.DB) SubscriptionRepository {
	return &subscriptionRepository{db: db}
}

func (r *subscriptionRepository) Create(subscription *models.Subscription) error {
	query := `
		INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		query,
		subscription.ServiceName,
		subscription.Price,
		subscription.UserID,
		subscription.StartDate,
		subscription.EndDate,
	).Scan(&subscription.ID, &subscription.CreatedAt, &subscription.UpdatedAt)

	if err != nil {
		log.Printf("Ошибка создания подписки: %v", err)
		return fmt.Errorf("ошибка создания подписки: %w", err)
	}

	log.Printf("Подписка создана с ID: %d", subscription.ID)
	return nil
}

func (r *subscriptionRepository) GetByID(id int) (*models.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE id = $1
	`

	subscription := &models.Subscription{}
	err := r.db.QueryRow(query, id).Scan(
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
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("подписка с ID %d не найдена", id)
		}
		log.Printf("Ошибка получения подписки по ID %d: %v", id, err)
		return nil, fmt.Errorf("ошибка получения подписки: %w", err)
	}

	return subscription, nil
}

func (r *subscriptionRepository) GetAll(limit, offset int) ([]*models.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		log.Printf("Ошибка получения списка подписок: %v", err)
		return nil, fmt.Errorf("ошибка получения списка подписок: %w", err)
	}
	defer rows.Close()

	var subscriptions []*models.Subscription
	for rows.Next() {
		subscription := &models.Subscription{}
		err := rows.Scan(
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
			log.Printf("Ошибка сканирования строки подписки: %v", err)
			return nil, fmt.Errorf("ошибка сканирования подписки: %w", err)
		}
		subscriptions = append(subscriptions, subscription)
	}

	return subscriptions, nil
}

func (r *subscriptionRepository) Update(id int, subscription *models.Subscription) error {
	query := `
		UPDATE subscriptions 
		SET service_name = $1, price = $2, user_id = $3, start_date = $4, end_date = $5, updated_at = CURRENT_TIMESTAMP
		WHERE id = $6
		RETURNING updated_at
	`

	err := r.db.QueryRow(
		query,
		subscription.ServiceName,
		subscription.Price,
		subscription.UserID,
		subscription.StartDate,
		subscription.EndDate,
		id,
	).Scan(&subscription.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("подписка с ID %d не найдена", id)
		}
		log.Printf("Ошибка обновления подписки с ID %d: %v", id, err)
		return fmt.Errorf("ошибка обновления подписки: %w", err)
	}

	log.Printf("Подписка с ID %d обновлена", id)
	return nil
}

func (r *subscriptionRepository) Delete(id int) error {
	query := `DELETE FROM subscriptions WHERE id = $1`

	result, err := r.db.Exec(query, id)
	if err != nil {
		log.Printf("Ошибка удаления подписки с ID %d: %v", id, err)
		return fmt.Errorf("ошибка удаления подписки: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка получения количества затронутых строк: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("подписка с ID %d не найдена", id)
	}

	log.Printf("Подписка с ID %d удалена", id)
	return nil
}

func (r *subscriptionRepository) GetTotalCost(userID *uuid.UUID, serviceName *string, startPeriod, endPeriod *string) (int, int, error) {
	query := `
		SELECT COALESCE(SUM(price), 0), COUNT(*)
		FROM subscriptions
		WHERE 1=1
	`
	args := []interface{}{}
	argIndex := 1

	if userID != nil {
		query += fmt.Sprintf(" AND user_id = $%d", argIndex)
		args = append(args, *userID)
		argIndex++
	}

	if serviceName != nil {
		query += fmt.Sprintf(" AND service_name = $%d", argIndex)
		args = append(args, *serviceName)
		argIndex++
	}

	if startPeriod != nil {
		query += fmt.Sprintf(" AND start_date >= $%d", argIndex)
		args = append(args, *startPeriod)
		argIndex++
	}

	if endPeriod != nil {
		query += fmt.Sprintf(" AND (end_date IS NULL OR end_date <= $%d)", argIndex)
		args = append(args, *endPeriod)
		argIndex++
	}

	var totalCost, count int
	err := r.db.QueryRow(query, args...).Scan(&totalCost, &count)
	if err != nil {
		log.Printf("Ошибка расчета общей стоимости: %v", err)
		return 0, 0, fmt.Errorf("ошибка расчета общей стоимости: %w", err)
	}

	log.Printf("Рассчитана общая стоимость: %d руб. для %d подписок", totalCost, count)
	return totalCost, count, nil
}
