package middleware

import (
	"log"
	"net/http"

	"appdrop-backend/internal/response"
	"github.com/gin-gonic/gin"
)

func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic recovered: %v", rec)
				response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
			}
		}()

		c.Next()
	}
}

