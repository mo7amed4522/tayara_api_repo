package global

import (
	"time"

	"gorm.io/gorm"
)

type GVA_MODEL struct {
	CreatedAt time.Time      `gorm:"index" json:"created_at"` // Created time
	UpdatedAt time.Time      `gorm:"index" json:"updated_at"` // Updated time
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`          // Deleted time
}
