package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type WidgetType string

const (
	WidgetTypeBanner      WidgetType = "banner"
	WidgetTypeProductGrid WidgetType = "product_grid"
	WidgetTypeText        WidgetType = "text"
	WidgetTypeImage       WidgetType = "image"
	WidgetTypeSpacer      WidgetType = "spacer"
)

var AllowedWidgetTypes = map[WidgetType]struct{}{
	WidgetTypeBanner:      {},
	WidgetTypeProductGrid: {},
	WidgetTypeText:        {},
	WidgetTypeImage:       {},
	WidgetTypeSpacer:      {},
}

type Widget struct {
	ID        uuid.UUID      `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	PageID    uuid.UUID      `json:"page_id" gorm:"type:uuid;not null;index"`
	Type      WidgetType     `json:"type" gorm:"type:widget_type;not null"`
	Position  int            `json:"position" gorm:"not null"`
	Config    datatypes.JSON `json:"config,omitempty" gorm:"type:jsonb"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

func (Widget) TableName() string {
	return "widgets"
}
