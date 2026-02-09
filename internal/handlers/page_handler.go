package handlers

import (
	"net/http"

	"appdrop-backend/internal/models"
	"appdrop-backend/internal/response"
	"appdrop-backend/internal/validation"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PageHandler struct {
	db *gorm.DB
}

type createPageRequest struct {
	Name   string `json:"name"`
	Route  string `json:"route"`
	IsHome bool   `json:"is_home"`
}

type updatePageRequest struct {
	Name   *string `json:"name"`
	Route  *string `json:"route"`
	IsHome *bool   `json:"is_home"`
}

func NewPageHandler(db *gorm.DB) *PageHandler {
	return &PageHandler{db: db}
}

func (h *PageHandler) ListPages(c *gin.Context) {
	var pages []models.Page
	if err := h.db.Order("created_at ASC").Find(&pages).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
		return
	}

	c.JSON(http.StatusOK, pages)
}

func (h *PageHandler) GetPage(c *gin.Context) {
	pageID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	var page models.Page
	err := h.db.
		Preload("Widgets", func(db *gorm.DB) *gorm.DB {
			return db.Order("position ASC")
		}).
		First(&page, "id = ?", pageID).Error

	if err != nil {
		if isNotFound(err) {
			response.Error(c, http.StatusNotFound, response.CodeNotFound, "Page not found")
			return
		}

		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
		return
	}

	c.JSON(http.StatusOK, page)
}

func (h *PageHandler) CreatePage(c *gin.Context) {
	var req createPageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeValidationError, "Invalid request body")
		return
	}

	name, err := validation.NormalizeRequiredField(req.Name, "name")
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeValidationError, err.Error())
		return
	}

	route, err := validation.NormalizeRequiredField(req.Route, "route")
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeValidationError, err.Error())
		return
	}

	if req.IsHome {
		var homeCount int64
		if err := h.db.Model(&models.Page{}).Where("is_home = ?", true).Count(&homeCount).Error; err != nil {
			response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
			return
		}
		if homeCount > 0 {
			response.Error(c, http.StatusConflict, response.CodeValidationError, "Only one page can be home")
			return
		}
	}

	var routeCount int64
	if err := h.db.Model(&models.Page{}).Where("route = ?", route).Count(&routeCount).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
		return
	}
	if routeCount > 0 {
		response.Error(c, http.StatusConflict, response.CodeValidationError, "Page route already exists")
		return
	}

	page := models.Page{
		Name:   name,
		Route:  route,
		IsHome: req.IsHome,
	}

	if err := h.db.Create(&page).Error; err != nil {
		if handleDBConstraintError(c, err) {
			return
		}
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
		return
	}

	c.JSON(http.StatusCreated, page)
}

func (h *PageHandler) UpdatePage(c *gin.Context) {
	pageID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	var page models.Page
	if err := h.db.First(&page, "id = ?", pageID).Error; err != nil {
		if isNotFound(err) {
			response.Error(c, http.StatusNotFound, response.CodeNotFound, "Page not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
		return
	}

	var req updatePageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeValidationError, "Invalid request body")
		return
	}

	if req.Name != nil {
		name, err := validation.NormalizeRequiredField(*req.Name, "name")
		if err != nil {
			response.Error(c, http.StatusBadRequest, response.CodeValidationError, err.Error())
			return
		}
		page.Name = name
	}

	if req.Route != nil {
		route, err := validation.NormalizeRequiredField(*req.Route, "route")
		if err != nil {
			response.Error(c, http.StatusBadRequest, response.CodeValidationError, err.Error())
			return
		}

		var routeCount int64
		if err := h.db.Model(&models.Page{}).Where("route = ? AND id <> ?", route, pageID).Count(&routeCount).Error; err != nil {
			response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
			return
		}
		if routeCount > 0 {
			response.Error(c, http.StatusConflict, response.CodeValidationError, "Page route already exists")
			return
		}

		page.Route = route
	}

	if req.IsHome != nil {
		if *req.IsHome {
			var homeCount int64
			if err := h.db.Model(&models.Page{}).Where("is_home = ? AND id <> ?", true, pageID).Count(&homeCount).Error; err != nil {
				response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
				return
			}
			if homeCount > 0 {
				response.Error(c, http.StatusConflict, response.CodeValidationError, "Only one page can be home")
				return
			}
		}

		page.IsHome = *req.IsHome
	}

	if err := h.db.Save(&page).Error; err != nil {
		if handleDBConstraintError(c, err) {
			return
		}

		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
		return
	}

	c.JSON(http.StatusOK, page)
}

func (h *PageHandler) DeletePage(c *gin.Context) {
	pageID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	var page models.Page
	if err := h.db.First(&page, "id = ?", pageID).Error; err != nil {
		if isNotFound(err) {
			response.Error(c, http.StatusNotFound, response.CodeNotFound, "Page not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
		return
	}

	if page.IsHome {
		response.Error(c, http.StatusConflict, response.CodeValidationError, "Cannot delete home page")
		return
	}

	if err := h.db.Delete(&page).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Page deleted successfully"})
}
