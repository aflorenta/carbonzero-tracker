package handler

import (
	"carbonzero-tracker/backend/internal/core/domain"
	"carbonzero-tracker/backend/internal/core/services"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type ActivityHandler struct {
	recordUserCase *services.RecordActivityUseCase
	getUserCase    *services.GetActivitiesUseCase
}

func NewActivityHandler(
	recordUserCase *services.RecordActivityUseCase,
	getUserCase *services.GetActivitiesUseCase, // Injected dependency
) *ActivityHandler {
	return &ActivityHandler{
		recordUserCase: recordUserCase,
		getUserCase:    getUserCase,
	}
}

type CreateActivityRequest struct {
	UserID   string  `json:"user_id" binding:"required"`
	Type     string  `json:"type" binding:"required,oneof=car_travel flight public_transport boat bike"`
	Distance float64 `json:"distance" binding:"required,gt=0"`
}

// CreateActivity godoc
// @Summary      Record a new activity
// @Description  Calculate Co2 emissions and record an activity
// @Tags         activities
// @Accept       json
// @Produce      json
// @Param        activity  body      CreateActivityRequest  true  "Activity Request"
// @Success      201       {object}  map[string]string
// @Failure      400       {object}  map[string]string
// @Failure      500       {object}  map[string]string
// @Router       /activities [post]
func (h *ActivityHandler) CreateActivity(c *gin.Context) {
	var req CreateActivityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Sanitize input
	req.Type = sanitize(req.Type)

	cmd := services.RecordActivityCommand{
		UserID:       req.UserID,
		ActivityType: domain.ActivityType(req.Type),
		Distance:     req.Distance,
	}

	if err := h.recordUserCase.Execute(c.Request.Context(), cmd); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to record activity"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"status": "activity recorded"})
}

// GetActivities godoc
// @Summary      Get user activities
// @Description  Retrieve all activities for a specific user
// @Tags         activities
// @Produce      json
// @Param        user_id   query     string  true  "User ID"
// @Success      200       {array}   domain.CarbonActivity
// @Failure      400       {object}  map[string]string
// @Failure      500       {object}  map[string]string
// @Router       /activities [get]
func (h *ActivityHandler) GetActivities(c *gin.Context) {
	userID := c.DefaultQuery("user_id", "")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	activities, err := h.getUserCase.Execute(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get activities"})
		return
	}

	c.JSON(http.StatusOK, activities)
}

func (h *ActivityHandler) RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api/v1")
	{
		api.POST("/activities", h.CreateActivity)
		api.GET("/activities", h.GetActivities)
	}
}

func sanitize(s string) string {
	// Basic sanitization: replace < and > to prevent simple XSS if reflected
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	return s
}
