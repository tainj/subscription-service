package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tainj/subscription-service/internal/domain"
	"github.com/tainj/subscription-service/internal/http/dto"
)

type SubscriptionService interface {
	CreateSubscription(ctx context.Context, req *dto.CreateSubscriptionRequest) (*dto.CreateSubscriptionResponse, error)
	ListSubscriptions(ctx context.Context, req *dto.ListSubscriptionsRequest) (*dto.ListSubscriptionsResponse, error)
	GetSubscriptionsSummary(ctx context.Context, req *dto.GetSubscriptionSummaryRequest) (*dto.GetSubscriptionSummaryResponse, error)
	GetSubscription(ctx context.Context, req *dto.GetSubscriptionRequest) (*dto.GetSubscriptionResponse, error)
	UpdateSubscription(ctx context.Context, req *dto.UpdateSubscriptionRequest, id string) (*dto.UpdateSubscriptionResponse, error)
	DeleteSubscription(ctx context.Context, req *dto.DeleteSubscriptionRequest) (*dto.DeleteSubscriptionResponse, error)
}

type Handler struct {
	svc    SubscriptionService
	logger *slog.Logger
}

func New(svc SubscriptionService, logger *slog.Logger) *Handler {
	return &Handler{
		svc:    svc,
		logger: logger.With(slog.String("layer", "transport")),
	}
}

func (h *Handler) RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api")
	{
		subscriptions := api.Group("/subscriptions")
		{
			subscriptions.POST("", h.CreateSubscription)
			subscriptions.GET("", h.ListSubscriptions)
			subscriptions.GET("/:id", h.GetSubscription)
			subscriptions.PUT("/:id", h.UpdateSubscription)
			subscriptions.DELETE("/:id", h.DeleteSubscription)
			subscriptions.GET("/summary", h.GetSubscriptionsSummary)
		}
	}
}

// Placeholder methods for subscription handlers
func (h *Handler) CreateSubscription(c *gin.Context) {
	var req dto.CreateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.APIResponse{Error: &dto.APIError{Code: "invalid_request", Message: err.Error()}})
		return
	}

	ctx := c.Request.Context()
	userResp, err := h.svc.CreateSubscription(ctx, &req)
	if err != nil {
		h.logger.Warn("create subscription failed", "error", err.Error())
		c.JSON(http.StatusBadRequest, dto.APIResponse{Error: &dto.APIError{Code: "create_subscription_failed", Message: err.Error()}})
		return
	}

	c.JSON(http.StatusCreated, dto.APIResponse{Data: userResp})
}

func (h *Handler) ListSubscriptions(c *gin.Context) {
	var req dto.ListSubscriptionsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.APIResponse{Error: &dto.APIError{Code: "invalid_request", Message: err.Error()}})
		return
	}

	ctx := c.Request.Context()
	subscriptions, err := h.svc.ListSubscriptions(ctx, &req)
	if err != nil {
		h.logger.Warn("list subscriptions failed", "error", err.Error())
		c.JSON(http.StatusInternalServerError, dto.APIResponse{Error: &dto.APIError{Code: "list_subscriptions_failed", Message: err.Error()}})
		return
	}

	c.JSON(http.StatusOK, dto.APIResponse{Data: subscriptions})
}

func (h *Handler) GetSubscription(c *gin.Context) {
	var req dto.GetSubscriptionRequest
	if err := c.ShouldBindUri(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.APIResponse{Error: &dto.APIError{Code: "invalid_request", Message: err.Error()}})
		return
	}

	ctx := c.Request.Context()
	subscription, err := h.svc.GetSubscription(ctx, &req)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, dto.APIResponse{Error: &dto.APIError{Code: "subscription_not_found", Message: err.Error()}})
			return
		}
		h.logger.Warn("get subscription failed", "error", err.Error())
		c.JSON(http.StatusInternalServerError, dto.APIResponse{Error: &dto.APIError{Code: "get_subscription_failed", Message: err.Error()}})
		return
	}

	c.JSON(http.StatusOK, dto.APIResponse{Data: subscription})
}

func (h *Handler) UpdateSubscription(c *gin.Context) {
	var req dto.UpdateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.APIResponse{Error: &dto.APIError{Code: "invalid_request", Message: err.Error()}})
		return
	}

	id := c.Param("id")
	ctx := c.Request.Context()
	updatedSubscription, err := h.svc.UpdateSubscription(ctx, &req, id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, dto.APIResponse{Error: &dto.APIError{Code: "subscription_not_found", Message: err.Error()}})
			return
		}
		h.logger.Warn("update subscription failed", "error", err.Error())
		c.JSON(http.StatusInternalServerError, dto.APIResponse{Error: &dto.APIError{Code: "update_subscription_failed", Message: err.Error()}})
		return
	}

	c.JSON(http.StatusOK, dto.APIResponse{Data: updatedSubscription})
}

func (h *Handler) DeleteSubscription(c *gin.Context) {
	var req dto.DeleteSubscriptionRequest
	if err := c.ShouldBindUri(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.APIResponse{Error: &dto.APIError{Code: "invalid_request", Message: err.Error()}})
		return
	}

	ctx := c.Request.Context()
	resp, err := h.svc.DeleteSubscription(ctx, &req)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, dto.APIResponse{Error: &dto.APIError{Code: "subscription_not_found", Message: err.Error()}})
			return
		}
		h.logger.Warn("delete subscription failed", "error", err.Error())
		c.JSON(http.StatusInternalServerError, dto.APIResponse{Error: &dto.APIError{Code: "delete_subscription_failed", Message: err.Error()}})
		return
	}

	c.JSON(http.StatusOK, dto.APIResponse{Data: resp})
}

func (h *Handler) GetSubscriptionsSummary(c *gin.Context) {
	var req dto.GetSubscriptionSummaryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.APIResponse{Error: &dto.APIError{Code: "invalid_request", Message: err.Error()}})
		return
	}

	ctx := c.Request.Context()
	summary, err := h.svc.GetSubscriptionsSummary(ctx, &req)
	if err != nil {
		h.logger.Warn("get subscriptions summary failed", "error", err.Error())
		c.JSON(http.StatusInternalServerError, dto.APIResponse{Error: &dto.APIError{Code: "get_subscriptions_summary_failed", Message: err.Error()}})
		return
	}

	c.JSON(http.StatusOK, dto.APIResponse{Data: summary})
}
