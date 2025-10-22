package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"github.com/bididudobackend/server/internal/models"
	"github.com/bididudobackend/server/internal/service"
)

type PresenceHandler struct {
	service  *service.PresenceService
	validate *validator.Validate
}

func NewPresenceHandler(service *service.PresenceService) *PresenceHandler {
	return &PresenceHandler{service: service, validate: validator.New()}
}

func (h *PresenceHandler) RegisterRoutes(router *gin.RouterGroup) {
	router.POST("/presence", h.upsertPresence)
	router.GET("/presence/current", h.getCurrent)
	router.GET("/presence/history", h.listHistory)
}

func (h *PresenceHandler) upsertPresence(c *gin.Context) {
	uid := c.Param("uid")
	var req models.PresenceUpsertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	snapshot, err := h.service.UpsertPresence(c.Request.Context(), uid, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, snapshot)
}

func (h *PresenceHandler) getCurrent(c *gin.Context) {
	uid := c.Param("uid")
	snapshot, err := h.service.GetCurrent(c.Request.Context(), uid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, snapshot)
}

func (h *PresenceHandler) listHistory(c *gin.Context) {
	uid := c.Param("uid")
	var query models.PresenceHistoryQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var since *time.Time
	if query.Since != "" {
		parsed, err := time.Parse(time.RFC3339, query.Since)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid since"})
			return
		}
		since = &parsed
	}
	history, err := h.service.ListHistory(c.Request.Context(), uid, since, query.Limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, history)
}
