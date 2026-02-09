package models

import (
	"time"

	"github.com/google/uuid"
)

type Page struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name      string    `json:"name" gorm:"type:text;not null"`
	Route     string    `json:"route" gorm:"type:text;not null;uniqueIndex:idx_pages_route"`
	IsHome    bool      `json:"is_home" gorm:"not null;default:false"`
	Widgets   []Widget  `json:"widgets,omitempty" gorm:"foreignKey:PageID;constraint:OnDelete:CASCADE,OnUpdate:CASCADE"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Page) TableName() string {
	return "pages"
}

