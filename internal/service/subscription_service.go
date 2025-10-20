package service

import (
	"fmt"
	"log"
	"subscriptions/internal/models"
	"subscriptions/internal/repository"
)

type SubscriptionService interface {
	CreateSubscription(req *models.CreateSubscriptionRequest) (*models.Subscription, error)
	GetSubscription(id int) (*models.Subscription, error)
	GetSubscriptions(limit, offset int) ([]*models.Subscription, error)
	UpdateSubscription(id int, req *models.UpdateSubscriptionRequest) (*models.Subscription, error)
	DeleteSubscription(id int) error
	GetTotalCost(req *models.TotalCostRequest) (*models.TotalCostResponse, error)
}

type subscriptionService struct {
	repo repository.SubscriptionRepository
}

func NewSubscriptionService(repo repository.SubscriptionRepository) SubscriptionService {
	return &subscriptionService{repo: repo}
}

func (s *subscriptionService) CreateSubscription(req *models.CreateSubscriptionRequest) (*models.Subscription, error) {
	log.Printf("Создание подписки для пользователя %s на сервис %s", req.UserID, req.ServiceName)

	// Валидация даты
	if err := s.validateDate(req.StartDate); err != nil {
		return nil, fmt.Errorf("неверный формат даты начала: %w", err)
	}

	if req.EndDate != nil {
		if err := s.validateDate(*req.EndDate); err != nil {
			return nil, fmt.Errorf("неверный формат даты окончания: %w", err)
		}
	}

	subscription := &models.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
	}

	if err := s.repo.Create(subscription); err != nil {
		return nil, err
	}

	log.Printf("Подписка успешно создана с ID: %d", subscription.ID)
	return subscription, nil
}

func (s *subscriptionService) GetSubscription(id int) (*models.Subscription, error) {
	log.Printf("Получение подписки с ID: %d", id)

	subscription, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	log.Printf("Подписка с ID %d найдена", id)
	return subscription, nil
}

func (s *subscriptionService) GetSubscriptions(limit, offset int) ([]*models.Subscription, error) {
	log.Printf("Получение списка подписок (лимит: %d, смещение: %d)", limit, offset)

	subscriptions, err := s.repo.GetAll(limit, offset)
	if err != nil {
		return nil, err
	}

	log.Printf("Найдено %d подписок", len(subscriptions))
	return subscriptions, nil
}

func (s *subscriptionService) UpdateSubscription(id int, req *models.UpdateSubscriptionRequest) (*models.Subscription, error) {
	log.Printf("Обновление подписки с ID: %d", id)

	// Получаем существующую подписку
	existing, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Обновляем только переданные поля
	if req.ServiceName != nil {
		existing.ServiceName = *req.ServiceName
	}
	if req.Price != nil {
		existing.Price = *req.Price
	}
	if req.UserID != nil {
		existing.UserID = *req.UserID
	}
	if req.StartDate != nil {
		if err := s.validateDate(*req.StartDate); err != nil {
			return nil, fmt.Errorf("неверный формат даты начала: %w", err)
		}
		existing.StartDate = *req.StartDate
	}
	if req.EndDate != nil {
		if *req.EndDate != "" {
			if err := s.validateDate(*req.EndDate); err != nil {
				return nil, fmt.Errorf("неверный формат даты окончания: %w", err)
			}
		}
		existing.EndDate = req.EndDate
	}

	if err := s.repo.Update(id, existing); err != nil {
		return nil, err
	}

	log.Printf("Подписка с ID %d успешно обновлена", id)
	return existing, nil
}

func (s *subscriptionService) DeleteSubscription(id int) error {
	log.Printf("Удаление подписки с ID: %d", id)

	if err := s.repo.Delete(id); err != nil {
		return err
	}

	log.Printf("Подписка с ID %d успешно удалена", id)
	return nil
}

func (s *subscriptionService) GetTotalCost(req *models.TotalCostRequest) (*models.TotalCostResponse, error) {
	log.Printf("Расчет общей стоимости подписок")

	// Валидация периодов
	if req.StartPeriod != nil {
		if err := s.validateDate(*req.StartPeriod); err != nil {
			return nil, fmt.Errorf("неверный формат начального периода: %w", err)
		}
	}
	if req.EndPeriod != nil {
		if err := s.validateDate(*req.EndPeriod); err != nil {
			return nil, fmt.Errorf("неверный формат конечного периода: %w", err)
		}
	}

	totalCost, count, err := s.repo.GetTotalCost(req.UserID, req.ServiceName, req.StartPeriod, req.EndPeriod)
	if err != nil {
		return nil, err
	}

	log.Printf("Общая стоимость: %d руб. для %d подписок", totalCost, count)
	return &models.TotalCostResponse{
		TotalCost: totalCost,
		Count:     count,
	}, nil
}

// validateDate проверяет формат даты MM-YYYY
func (s *subscriptionService) validateDate(date string) error {
	if len(date) != 7 {
		return fmt.Errorf("дата должна быть в формате MM-YYYY")
	}

	if date[2] != '-' {
		return fmt.Errorf("дата должна быть в формате MM-YYYY")
	}

	// Проверяем, что месяц и год являются числами
	month := date[:2]
	year := date[3:]
	
	// Проверяем, что месяц от 01 до 12
	if month < "01" || month > "12" {
		return fmt.Errorf("месяц должен быть от 01 до 12")
	}
	
	// Проверяем, что год состоит из 4 цифр
	if len(year) != 4 {
		return fmt.Errorf("год должен состоять из 4 цифр")
	}

	return nil
}
