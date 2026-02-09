package router

import (
	"net/http"

	"appdrop-backend/internal/handlers"
	"appdrop-backend/internal/middleware"
	"appdrop-backend/internal/response"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func New(db *gorm.DB) *gin.Engine {
	r := gin.New()
	r.Use(middleware.RequestLogger(), middleware.Recovery())

	pageHandler := handlers.NewPageHandler(db)
	widgetHandler := handlers.NewWidgetHandler(db)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.NoRoute(func(c *gin.Context) {
		response.Error(c, http.StatusNotFound, response.CodeNotFound, "Route not found")
	})

	r.NoMethod(func(c *gin.Context) {
		response.Error(c, http.StatusNotFound, response.CodeNotFound, "Route not found")
	})

	r.GET("/pages", pageHandler.ListPages)
	r.GET("/pages/:id", pageHandler.GetPage)
	r.POST("/pages", pageHandler.CreatePage)
	r.PUT("/pages/:id", pageHandler.UpdatePage)
	r.DELETE("/pages/:id", pageHandler.DeletePage)

	r.POST("/pages/:id/widgets", widgetHandler.CreateWidget)
	r.POST("/pages/:id/widgets/reorder", widgetHandler.ReorderWidgets)
	r.PUT("/widgets/:id", widgetHandler.UpdateWidget)
	r.DELETE("/widgets/:id", widgetHandler.DeleteWidget)

	return r
}
