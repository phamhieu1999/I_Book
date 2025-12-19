package auth

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"project1/internal/validation"
)

type TOTPHandler struct {
	totpSvc *TOTPService
	userSvc UserService
}

type UserService interface {
	GetByID(ctx context.Context, userID int64) (*UserInfo, error)
}

type UserInfo struct {
	ID    int64
	Email string
	Name  string
}

// UserServiceAdapter adapts user.Repository to TOTPHandler.UserService
type UserServiceAdapter struct {
	GetByIDFunc func(ctx context.Context, userID int64) (*UserInfo, error)
}

func (a *UserServiceAdapter) GetByID(ctx context.Context, userID int64) (*UserInfo, error) {
	if a.GetByIDFunc != nil {
		return a.GetByIDFunc(ctx, userID)
	}
	return nil, fmt.Errorf("GetByID not implemented")
}

func NewTOTPHandler(totpSvc *TOTPService, userSvc UserService) *TOTPHandler {
	return &TOTPHandler{
		totpSvc: totpSvc,
		userSvc: userSvc,
	}
}

type generate2FARequest struct {
	// No body needed, userID from context
}

type generate2FAResponse struct {
	Secret string `json:"secret"`
	QRCode string `json:"qr_code_url"`
}

func (h *TOTPHandler) Generate2FA(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	uid, ok := userID.(int64)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user id"})
		return
	}

	// Get user email
	user, err := h.userSvc.GetByID(c.Request.Context(), uid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	secret, qrCodeURL, err := h.totpSvc.GenerateSecret(c.Request.Context(), uid, user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, generate2FAResponse{
		Secret: secret,
		QRCode: qrCodeURL,
	})
}

type enable2FARequest struct {
	Code string `json:"code" binding:"required"`
}

func (h *TOTPHandler) Enable2FA(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	uid, ok := userID.(int64)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user id"})
		return
	}

	var req enable2FARequest
	if err := validation.BindJSONWithValidation(c, &req); err != nil {
		return
	}

	if err := h.totpSvc.Enable2FA(c.Request.Context(), uid, req.Code); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

type disable2FARequest struct {
	// No body needed
}

func (h *TOTPHandler) Disable2FA(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	uid, ok := userID.(int64)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user id"})
		return
	}

	if err := h.totpSvc.Disable2FA(c.Request.Context(), uid); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

type verify2FARequest struct {
	Code string `json:"code" binding:"required"`
}

func (h *TOTPHandler) Verify2FA(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	uid, ok := userID.(int64)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user id"})
		return
	}

	var req verify2FARequest
	if err := validation.BindJSONWithValidation(c, &req); err != nil {
		return
	}

	valid, err := h.totpSvc.VerifyCode(c.Request.Context(), uid, req.Code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if !valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid code"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"valid": true})
}

