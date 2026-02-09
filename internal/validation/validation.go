package validation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"appdrop-backend/internal/models"
	"gorm.io/datatypes"
)

func NormalizeRequiredField(value string, field string) (string, error) {
	normalized := strings.TrimSpace(value)
	if normalized == "" {
		return "", fmt.Errorf("%s is required", field)
	}
	return normalized, nil
}

func NormalizeWidgetType(value string) (models.WidgetType, error) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	widgetType := models.WidgetType(normalized)
	if _, ok := models.AllowedWidgetTypes[widgetType]; !ok {
		return "", fmt.Errorf("widget type must be one of: banner, product_grid, text, image, spacer")
	}
	return widgetType, nil
}

func ParseOptionalJSONObject(raw json.RawMessage) (datatypes.JSON, error) {
	if len(raw) == 0 {
		return nil, nil
	}

	trimmed := bytes.TrimSpace(raw)
	if bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}

	var object map[string]any
	if err := json.Unmarshal(trimmed, &object); err != nil {
		return nil, fmt.Errorf("widget config must be valid JSON")
	}

	return datatypes.JSON(trimmed), nil
}

