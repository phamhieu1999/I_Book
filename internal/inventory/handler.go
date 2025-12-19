package inventory

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"project1/internal/apperr"
)

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) CheckLowStock(c *gin.Context) {
	thresholdStr := c.DefaultQuery("threshold", "10")
	threshold, err := strconv.ParseInt(thresholdStr, 10, 64)
	if err != nil || threshold < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid threshold"})
		return
	}

	alerts, err := h.svc.CheckLowStock(c.Request.Context(), threshold)
	if err != nil {
		status := http.StatusInternalServerError
		if apperr.IsCode(err, apperr.CodeInvalidInput) {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"alerts":    alerts,
		"count":     len(alerts),
		"threshold": threshold,
	})
}

func (h *Handler) AutoDisableOutOfStock(c *gin.Context) {
	count, err := h.svc.AutoDisableOutOfStock(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"disabled_count": count,
		"message":        "Out of stock books checked",
	})
}

