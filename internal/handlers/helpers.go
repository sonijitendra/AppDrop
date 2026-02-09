package handlers

import (
	"errors"
	"net/http"
	"strings"

	"appdrop-backend/internal/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

func parseUUIDParam(c *gin.Context, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(strings.TrimSpace(c.Param(name)))
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeValidationError, "Invalid UUID in path parameter")
		return uuid.Nil, false
	}
	return id, true
}

func isNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}

func handleDBConstraintError(c *gin.Context, err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}

	if pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "pages_route_key", "idx_pages_route":
			response.Error(c, http.StatusConflict, response.CodeValidationError, "Page route already exists")
			return true
		case "idx_pages_single_home":
			response.Error(c, http.StatusConflict, response.CodeValidationError, "Only one page can be home")
			return true
		}
	}

	return false
}
