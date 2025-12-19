package coupon

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"project1/internal/apperr"
)

type AdminHandler struct {
	svc Service
}

func NewAdminHandler(svc Service) *AdminHandler {
	return &AdminHandler{svc: svc}
}

type createCouponRequest struct {
	Code          string     `json:"code" binding:"required"`
	DiscountType  string     `json:"discount_type" binding:"required"`
	DiscountValue int64      `json:"discount_value" binding:"required"`
	MinOrderValue int64      `json:"min_order_value"`
	MaxUsage      *int64     `json:"max_usage"`
	ExpiresAt     *time.Time `json:"expires_at"`
}

type updateCouponRequest struct {
	Code          string     `json:"code" binding:"required"`
	DiscountType  string     `json:"discount_type" binding:"required"`
	DiscountValue int64      `json:"discount_value" binding:"required"`
	MinOrderValue int64      `json:"min_order_value"`
	MaxUsage      *int64     `json:"max_usage"`
	ExpiresAt     *time.Time `json:"expires_at"`
}

func (h *AdminHandler) Create(c *gin.Context) {
	var req createCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	coupon, err := h.svc.Create(c.Request.Context(), req.Code, req.DiscountType, req.DiscountValue, req.MinOrderValue, req.MaxUsage, req.ExpiresAt)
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
	c.JSON(http.StatusCreated, coupon)
}

func (h *AdminHandler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	search := c.Query("search")

	opts := ListOptions{
		Limit:  limit,
		Offset: offset,
		Search: search,
	}

	resp, err := h.svc.List(c.Request.Context(), opts)
	if err != nil {
		status := http.StatusInternalServerError
		if apperr.IsCode(err, apperr.CodeInvalidInput) {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *AdminHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	coupon, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		status := http.StatusInternalServerError
		if apperr.IsCode(err, apperr.CodeNotFound) {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, coupon)
}

func (h *AdminHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req updateCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	coupon, err := h.svc.Update(c.Request.Context(), id, req.Code, req.DiscountType, req.DiscountValue, req.MinOrderValue, req.MaxUsage, req.ExpiresAt)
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
	c.JSON(http.StatusOK, coupon)
}

func (h *AdminHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		status := http.StatusInternalServerError
		if apperr.IsCode(err, apperr.CodeNotFound) {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *AdminHandler) GetStats(c *gin.Context) {
	stats, err := h.svc.GetStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, stats)
}

