package payment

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

func (h *Handler) Create(c *gin.Context) {
	var req CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	payment, err := h.svc.Create(c.Request.Context(), req.OrderID, req.Method, req.Amount)
	if err != nil {
		status := http.StatusBadRequest
		if apperr.IsCode(err, apperr.CodeNotFound) {
			status = http.StatusNotFound
		} else if apperr.IsCode(err, apperr.CodeConflict) {
			status = http.StatusConflict
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, payment)
}

func (h *Handler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	payment, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		status := http.StatusInternalServerError
		if apperr.IsCode(err, apperr.CodeNotFound) {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, payment)
}

func (h *Handler) GetByOrderID(c *gin.Context) {
	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order_id"})
		return
	}

	payment, err := h.svc.GetByOrderID(c.Request.Context(), orderID)
	if err != nil {
		status := http.StatusInternalServerError
		if apperr.IsCode(err, apperr.CodeNotFound) {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, payment)
}

func (h *Handler) Process(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req ProcessPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	payment, err := h.svc.Process(c.Request.Context(), id, req.TransactionID)
	if err != nil {
		status := http.StatusBadRequest
		if apperr.IsCode(err, apperr.CodeNotFound) {
			status = http.StatusNotFound
		} else if apperr.IsCode(err, apperr.CodeInternal) {
			status = http.StatusInternalServerError
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, payment)
}

