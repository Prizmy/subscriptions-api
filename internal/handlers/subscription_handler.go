package handlers

import (
	"net/http"
	"strconv"
	"subscriptions/internal/models"
	"subscriptions/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SubscriptionHandler struct {
	service service.SubscriptionService
}

func NewSubscriptionHandler(service service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{service: service}
}

func (h *SubscriptionHandler) CreateSubscription(c *gin.Context) {
	var req models.CreateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверные данные запроса: " + err.Error()})
		return
	}

	subscription, err := h.service.CreateSubscription(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка создания подписки: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, subscription)
}

func (h *SubscriptionHandler) GetSubscription(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID подписки"})
		return
	}

	subscription, err := h.service.GetSubscription(id)
	if err != nil {
		if err.Error() == "подписка с ID "+idStr+" не найдена" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Подписка не найдена"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка получения подписки: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, subscription)
}

func (h *SubscriptionHandler) GetSubscriptions(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	subscriptions, err := h.service.GetSubscriptions(limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка получения списка подписок: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, subscriptions)
}

func (h *SubscriptionHandler) UpdateSubscription(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID подписки"})
		return
	}

	var req models.UpdateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверные данные запроса: " + err.Error()})
		return
	}

	subscription, err := h.service.UpdateSubscription(id, &req)
	if err != nil {
		if err.Error() == "подписка с ID "+idStr+" не найдена" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Подписка не найдена"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка обновления подписки: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, subscription)
}

func (h *SubscriptionHandler) DeleteSubscription(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID подписки"})
		return
	}

	err = h.service.DeleteSubscription(id)
	if err != nil {
		if err.Error() == "подписка с ID "+idStr+" не найдена" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Подписка не найдена"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка удаления подписки: " + err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *SubscriptionHandler) GetTotalCost(c *gin.Context) {
	req := &models.TotalCostRequest{}

	if userIDStr := c.Query("user_id"); userIDStr != "" {
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат UUID пользователя"})
			return
		}
		req.UserID = &userID
	}

	if serviceName := c.Query("service_name"); serviceName != "" {
		req.ServiceName = &serviceName
	}

	if startPeriod := c.Query("start_period"); startPeriod != "" {
		req.StartPeriod = &startPeriod
	}

	if endPeriod := c.Query("end_period"); endPeriod != "" {
		req.EndPeriod = &endPeriod
	}

	response, err := h.service.GetTotalCost(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка расчета стоимости: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}
