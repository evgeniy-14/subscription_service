package service

import (
	"database/sql"
	"errors"
	"strings"

	"subscription-service/internal/repository"
	"subscription-service/internal/types"

	"github.com/google/uuid"
)

func CreateSubscription(db *sql.DB, req *types.CreateSubscriptionRequest) (*types.Subscription, error) {

	if req.Price <= 0 {
		return nil, errors.New("price must be more than 0")
	}

	if strings.TrimSpace(req.ServiceName) == "" {
		return nil, errors.New("service name is required")
	}

	if !isValidDateFormat(req.StartDate) {
		return nil, errors.New("invalid start_date format, expected MM-YYYY")
	}

	sub := &types.Subscription{
		ID:          uuid.New().String(),
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
	}

	if err := repository.CreateSubscription(db, sub); err != nil {
		return nil, errors.New("error save subscription in db: " + err.Error())
	}

	return sub, nil
}

func GetAllSubscriptions(db *sql.DB) ([]types.Subscription, error) {
	return repository.GetAllSubscriptions(db)
}

func GetSubscriptionByID(db *sql.DB, id string) (*types.Subscription, error) {
	if id == "" {
		return nil, errors.New("id is required")
	}
	return repository.GetSubscriptionByID(db, id)
}

func UpdateSubscription(db *sql.DB, id string, req *types.UpdateSubscriptionRequest) (*types.Subscription, error) {

	sub, err := repository.GetSubscriptionByID(db, id)
	if err != nil {
		return nil, err
	}
	if sub == nil {
		return nil, errors.New("subscription not found")
	}

	// Обновляем только переданные поля
	if req.ServiceName != "" {
		sub.ServiceName = req.ServiceName
	}
	if req.Price > 0 {
		sub.Price = req.Price
	}
	if req.StartDate != "" {
		if !isValidDateFormat(req.StartDate) {
			return nil, errors.New("invalid start_date format, expected MM-YYYY")
		}
		sub.StartDate = req.StartDate
	}
	if req.EndDate != "" {
		sub.EndDate = req.EndDate
	}

	if err := repository.UpdateSubscription(db, sub); err != nil {
		return nil, err
	}

	return sub, nil
}

func DeleteSubscription(db *sql.DB, id string) error {
	if id == "" {
		return errors.New("id is required")
	}
	return repository.DeleteSubscription(db, id)
}

func CalculateTotalCost(db *sql.DB, userID, serviceName, periodStart, periodEnd string) (int, error) {
	subscriptions, err := repository.GetAllSubscriptions(db)
	if err != nil {
		return 0, err
	}

	total := 0
	for _, sub := range subscriptions {
		// Фильтр по user_id
		if userID != "" && sub.UserID != userID {
			continue
		}

		// Фильтр по service_name
		if serviceName != "" && sub.ServiceName != serviceName {
			continue
		}

		// Фильтр по периоду
		if !isInPeriod(sub.StartDate, sub.EndDate, periodStart, periodEnd) {
			continue
		}

		total += sub.Price
	}

	return total, nil
}

// Вспомогательные функции

func isValidDateFormat(date string) bool {
	if len(date) != 7 {
		return false
	}
	if date[2] != '-' {
		return false
	}
	return true
}

func isInPeriod(startDate, endDate, periodStart, periodEnd string) bool {
	// Если подписка началась позже окончания периода — не подходит
	if startDate > periodEnd {
		return false
	}
	// Если у подписки есть дата окончания и она закончилась раньше начала периода — не подходит
	if endDate != "" && endDate < periodStart {
		return false
	}
	return true
}
