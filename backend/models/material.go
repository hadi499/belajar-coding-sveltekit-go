package models

import (
	"time"

	"gorm.io/gorm"
)

// Material merepresentasikan tabel 'materials' di PostgreSQL
type Material struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Slug      string         `gorm:"type:varchar(100);uniqueIndex;not null" json:"slug"`
	Judul     string         `gorm:"type:varchar(255);not null" json:"judul"`
	Deskripsi string         `gorm:"type:text" json:"deskripsi"`
	KodeHTML  string         `gorm:"type:text;not null" json:"kode_html"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"` // Disembunyikan dari response JSON API
}
