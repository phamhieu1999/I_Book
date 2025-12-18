package book

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) List(c *gin.Context) {
	opts := ListOptions{}

	if q := c.Query("q"); q != "" {
		opts.Query = q
	}
	if v := c.Query("min_price"); v != "" {
		if p, err := strconv.ParseInt(v, 10, 64); err == nil {
			opts.MinPrice = p
		}
	}
	if v := c.Query("max_price"); v != "" {
		if p, err := strconv.ParseInt(v, 10, 64); err == nil {
			opts.MaxPrice = p
		}
	}
	if sort := c.Query("sort"); sort != "" {
		opts.Sort = sort
	}
	if v := c.Query("page"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			opts.Page = p
		}
	}
	if v := c.Query("page_size"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			opts.PageSize = p
		}
	}

	books, err := h.svc.List(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, books)
}

func (h *Handler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	book, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, book)
}


