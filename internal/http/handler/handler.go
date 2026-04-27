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

// CreateSubscription godoc
// @Summary Create a subscription
// @Description Create a new user subscription
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param request body dto.CreateSubscriptionRequest true "Create subscription payload" SchemaExample({"service_name":"Spotify Premium","price":599,"user_id":"3fa85f64-5717-4562-b3fc-2c963f66afa6","start_date":"01-2026","end_date":"12-2026"})
// @Success 201 {object} dto.CreateSubscriptionAPIResponse
// @Failure 400 {object} dto.APIResponse
// @Router /subscriptions [post]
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

// ListSubscriptions godoc
// @Summary List subscriptions
// @Description Get subscriptions with optional filters and pagination
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param user_id query string false "User ID (UUID)" example(3fa85f64-5717-4562-b3fc-2c963f66afa6)
// @Param service_name query string false "Service name" example(Spotify Premium)
// @Param start_from query string false "Start date from (MM-YYYY)" example(01-2026)
// @Param start_to query string false "Start date to (MM-YYYY)" example(12-2026)
// @Param limit query int false "Limit" example(20)
// @Param offset query int false "Offset" example(0)
// @Success 200 {object} dto.ListSubscriptionsAPIResponse
// @Failure 400 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /subscriptions [get]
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

// GetSubscription godoc
// @Summary Get subscription by ID
// @Description Retrieve one subscription by UUID
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "Subscription ID" example(7d2f5e6f-6ce0-4f19-9c88-1d57d4d7a6a1)
// @Success 200 {object} dto.GetSubscriptionAPIResponse
// @Failure 400 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /subscriptions/{id} [get]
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

// UpdateSubscription godoc
// @Summary Update subscription
// @Description Update subscription fields by UUID
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "Subscription ID" example(7d2f5e6f-6ce0-4f19-9c88-1d57d4d7a6a1)
// @Param request body dto.UpdateSubscriptionRequest true "Update subscription payload" SchemaExample({"service_name":"Spotify Premium","price":699,"start_date":"02-2026","end_date":"12-2026"})
// @Success 200 {object} dto.UpdateSubscriptionAPIResponse
// @Failure 400 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /subscriptions/{id} [put]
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

// DeleteSubscription godoc
// @Summary Delete subscription
// @Description Delete subscription by UUID
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "Subscription ID" example(7d2f5e6f-6ce0-4f19-9c88-1d57d4d7a6a1)
// @Success 200 {object} dto.DeleteSubscriptionAPIResponse
// @Failure 400 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /subscriptions/{id} [delete]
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

// GetSubscriptionsSummary godoc
// @Summary Get subscriptions summary
// @Description Calculate total subscription cost for period with optional filters
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param from query string true "Period start (MM-YYYY)" example(01-2026)
// @Param to query string true "Period end (MM-YYYY)" example(12-2026)
// @Param user_id query string false "User ID (UUID)" example(3fa85f64-5717-4562-b3fc-2c963f66afa6)
// @Param service_name query string false "Service name" example(Spotify Premium)
// @Success 200 {object} dto.GetSubscriptionSummaryAPIResponse
// @Failure 400 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /subscriptions/summary [get]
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
