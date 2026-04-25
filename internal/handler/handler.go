package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/tainj/subscription-service/internal/service"
)

type Handler struct {
	service *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{
		service: svc,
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
	// TODO: Implement
}

func (h *Handler) ListSubscriptions(c *gin.Context) {
	// TODO: Implement
}

func (h *Handler) GetSubscription(c *gin.Context) {
	// TODO: Implement
}

func (h *Handler) UpdateSubscription(c *gin.Context) {
	// TODO: Implement
}

func (h *Handler) DeleteSubscription(c *gin.Context) {
	// TODO: Implement
}

func (h *Handler) GetSubscriptionsSummary(c *gin.Context) {
	// TODO: Implement
}
