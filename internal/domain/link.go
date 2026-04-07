package domain

import "time"

type Link struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	ShortCode   string    `json:"short_code" gorm:"uniqueIndex;size:10;not null"`
	OriginalURL string    `json:"original_url" gorm:"not null"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	Visits      int64     `json:"visits" gorm:"default:0"`
}
