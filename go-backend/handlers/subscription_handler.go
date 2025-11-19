package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/iap/go-backend/dto"
	"github.com/iap/go-backend/services"
)

type SubscriptionHandler struct {
	subscriptionService *services.SubscriptionService
}

func NewSubscriptionHandler(subscriptionService *services.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{
		subscriptionService: subscriptionService,
	}
}

func (h *SubscriptionHandler) GetAllSubscriptions(c *gin.Context) {
	var pagination dto.PaginationRequest
	if err := c.ShouldBindQuery(&pagination); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "Bad Request",
			Message: err.Error(),
		})
		return
	}
	pagination.SetDefaults()

	result, err := h.subscriptionService.GetAllSubscriptions(pagination.Page, pagination.Size, pagination.SortBy, pagination.SortDir)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "Internal Server Error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *SubscriptionHandler) GetSubscriptionsByUserID(c *gin.Context) {
	userID := c.Param("userId")
	if userID == "" {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "Bad Request",
			Message: "userId is required",
		})
		return
	}

	result, err := h.subscriptionService.GetSubscriptionsByUserID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "Internal Server Error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *SubscriptionHandler) GetSubscriptionsByStatus(c *gin.Context) {
	status := c.Param("status")
	validStatuses := map[string]bool{
		"ACTIVE": true, "EXPIRED": true, "CANCELLED": true,
		"GRACE_PERIOD": true, "BILLING_RETRY": true,
	}

	if !validStatuses[status] {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "Bad Request",
			Message: "Invalid status. Must be one of: ACTIVE, EXPIRED, CANCELLED, GRACE_PERIOD, BILLING_RETRY",
		})
		return
	}

	var pagination dto.PaginationRequest
	if err := c.ShouldBindQuery(&pagination); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "Bad Request",
			Message: err.Error(),
		})
		return
	}
	pagination.SetDefaults()

	result, err := h.subscriptionService.GetSubscriptionsByStatus(status, pagination.Page, pagination.Size, pagination.SortBy, pagination.SortDir)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "Internal Server Error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}
