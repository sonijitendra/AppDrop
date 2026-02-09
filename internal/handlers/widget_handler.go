package handlers

import (
	"encoding/json"
	"net/http"

	"appdrop-backend/internal/models"
	"appdrop-backend/internal/response"
	"appdrop-backend/internal/validation"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WidgetHandler struct {
	db *gorm.DB
}

type createWidgetRequest struct {
	Type     string          `json:"type"`
	Position *int            `json:"position"`
	Config   json.RawMessage `json:"config"`
}

type updateWidgetRequest struct {
	Type     *string           `json:"type"`
	Position *int              `json:"position"`
	Config   *json.RawMessage  `json:"config"`
}

func NewWidgetHandler(db *gorm.DB) *WidgetHandler {
	return &WidgetHandler{db: db}
}

func (h *WidgetHandler) CreateWidget(c *gin.Context) {
	pageID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	if err := h.ensurePageExists(pageID); err != nil {
		if isNotFound(err) {
			response.Error(c, http.StatusNotFound, response.CodeNotFound, "Page not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
		return
	}

	var req createWidgetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeValidationError, "Invalid request body")
		return
	}

	widgetType, err := validation.NormalizeWidgetType(req.Type)
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeValidationError, err.Error())
		return
	}

	config, err := validation.ParseOptionalJSONObject(req.Config)
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeValidationError, err.Error())
		return
	}

	position, err := h.resolveWidgetPosition(pageID, req.Position)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
		return
	}

	widget := models.Widget{
		PageID:   pageID,
		Type:     widgetType,
		Position: position,
		Config:   config,
	}

	if err := h.db.Create(&widget).Error; err != nil {
		if handleDBConstraintError(c, err) {
			return
		}
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
		return
	}

	c.JSON(http.StatusCreated, widget)
}

func (h *WidgetHandler) UpdateWidget(c *gin.Context) {
	widgetID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	var widget models.Widget
	if err := h.db.First(&widget, "id = ?", widgetID).Error; err != nil {
		if isNotFound(err) {
			response.Error(c, http.StatusNotFound, response.CodeNotFound, "Widget not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
		return
	}

	var req updateWidgetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeValidationError, "Invalid request body")
		return
	}

	if req.Type != nil {
		widgetType, err := validation.NormalizeWidgetType(*req.Type)
		if err != nil {
			response.Error(c, http.StatusBadRequest, response.CodeValidationError, err.Error())
			return
		}
		widget.Type = widgetType
	}

	if req.Position != nil {
		widget.Position = *req.Position
	}

	if req.Config != nil {
		config, err := validation.ParseOptionalJSONObject(*req.Config)
		if err != nil {
			response.Error(c, http.StatusBadRequest, response.CodeValidationError, err.Error())
			return
		}
		widget.Config = config
	}

	if err := h.db.Save(&widget).Error; err != nil {
		if handleDBConstraintError(c, err) {
			return
		}
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
		return
	}

	c.JSON(http.StatusOK, widget)
}

func (h *WidgetHandler) DeleteWidget(c *gin.Context) {
	widgetID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	result := h.db.Delete(&models.Widget{}, "id = ?", widgetID)
	if result.Error != nil {
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
		return
	}

	if result.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, response.CodeNotFound, "Widget not found")
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Widget deleted successfully"})
}

func (h *WidgetHandler) ReorderWidgets(c *gin.Context) {
	pageID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	if err := h.ensurePageExists(pageID); err != nil {
		if isNotFound(err) {
			response.Error(c, http.StatusNotFound, response.CodeNotFound, "Page not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
		return
	}

	var payload []string
	if err := c.ShouldBindJSON(&payload); err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeValidationError, "Invalid request body; expected array of widget IDs")
		return
	}

	var existingWidgets []models.Widget
	if err := h.db.Where("page_id = ?", pageID).Find(&existingWidgets).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
		return
	}

	if len(payload) != len(existingWidgets) {
		response.Error(c, http.StatusBadRequest, response.CodeValidationError, "Widget reorder payload must include all widgets exactly once")
		return
	}

	existingMap := make(map[uuid.UUID]struct{}, len(existingWidgets))
	for _, widget := range existingWidgets {
		existingMap[widget.ID] = struct{}{}
	}

	orderedIDs := make([]uuid.UUID, 0, len(payload))
	seen := make(map[uuid.UUID]struct{}, len(payload))
	for _, idStr := range payload {
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.Error(c, http.StatusBadRequest, response.CodeValidationError, "Widget reorder payload contains invalid UUID")
			return
		}
		if _, ok := seen[id]; ok {
			response.Error(c, http.StatusBadRequest, response.CodeValidationError, "Widget reorder payload must include all widgets exactly once")
			return
		}
		if _, ok := existingMap[id]; !ok {
			response.Error(c, http.StatusBadRequest, response.CodeValidationError, "Widget reorder payload contains widget not in target page")
			return
		}

		seen[id] = struct{}{}
		orderedIDs = append(orderedIDs, id)
	}

	tx := h.db.Begin()
	if tx.Error != nil {
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
		return
	}

	for index, widgetID := range orderedIDs {
		if err := tx.Model(&models.Widget{}).
			Where("id = ? AND page_id = ?", widgetID, pageID).
			Update("position", index+1).Error; err != nil {
			tx.Rollback()
			response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
			return
		}
	}

	if err := tx.Commit().Error; err != nil {
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
		return
	}

	var reordered []models.Widget
	if err := h.db.Where("page_id = ?", pageID).Order("position ASC").Find(&reordered).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"page_id": pageID,
		"widgets": reordered,
	})
}

func (h *WidgetHandler) ensurePageExists(pageID uuid.UUID) error {
	return h.db.First(&models.Page{}, "id = ?", pageID).Error
}

func (h *WidgetHandler) resolveWidgetPosition(pageID uuid.UUID, requested *int) (int, error) {
	if requested != nil {
		return *requested, nil
	}

	var maxPosition int
	if err := h.db.Model(&models.Widget{}).
		Where("page_id = ?", pageID).
		Select("COALESCE(MAX(position), 0)").
		Scan(&maxPosition).Error; err != nil {
		return 0, err
	}

	return maxPosition + 1, nil
}

