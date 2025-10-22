package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/bididudobackend/server/internal/models"
	"github.com/bididudobackend/server/internal/service"
)

type CalendarHandler struct {
	service *service.CalendarService
}

func NewCalendarHandler(service *service.CalendarService) *CalendarHandler {
	return &CalendarHandler{service: service}
}

func (h *CalendarHandler) RegisterRoutes(router *gin.RouterGroup) {
	router.POST("/calendars/:calendar_id", h.upsertCalendar)
	router.GET("/calendars/:calendar_id", h.getCalendar)
	router.GET("/calendars/:calendar_id/versions", h.listVersions)
	router.GET("/calendars/:calendar_id/versions/:version_id", h.getVersion)
}

func (h *CalendarHandler) upsertCalendar(c *gin.Context) {
	uid := c.Param("uid")
	calendarID := c.Param("calendar_id")
	var req models.CalendarUpsertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	head, err := h.service.UpsertCalendar(c.Request.Context(), uid, calendarID, req.Content)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, head)
}

func (h *CalendarHandler) getCalendar(c *gin.Context) {
	uid := c.Param("uid")
	calendarID := c.Param("calendar_id")
	head, err := h.service.GetCalendar(c.Request.Context(), uid, calendarID)
	if err != nil {
		status := http.StatusInternalServerError
		if isNotFound(err) {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, head)
}

func (h *CalendarHandler) listVersions(c *gin.Context) {
	uid := c.Param("uid")
	calendarID := c.Param("calendar_id")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "3"))
	versions, err := h.service.ListVersions(c.Request.Context(), uid, calendarID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, versions)
}

func (h *CalendarHandler) getVersion(c *gin.Context) {
	uid := c.Param("uid")
	versionID := c.Param("version_id")
	version, err := h.service.GetVersion(c.Request.Context(), uid, versionID)
	if err != nil {
		status := http.StatusInternalServerError
		if isNotFound(err) {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, version)
}

func isNotFound(err error) bool {
	if err == nil {
		return false
	}
	return status.Code(err) == codes.NotFound
}
