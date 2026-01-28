package storage

import (
	"time"
	//"gorm.io/gorm"
)

type User struct {
	ID        int64 `gorm:"primaryKey"`
	Username  string
	FirstName string
	LastName  string
	CreatedAt time.Time
	Requests  []GenerationRequest
}

type GenerationRequest struct {
	ID             uint `gorm:"primaryKey"`
	UserID         int64
	Prompt         string `gorm:"type:text"`
	NegativePrompt string `gorm:"type:text"`
	Style          string // "realistic", "anime", "sketch", "watercolor"
	GarmentType    string // "t-shirt", "hoodie", "dress", "shoes"
	Status         string // "pending", "processing", "completed", "failed"
	ImageURL       string
	CreatedAt      time.Time
	CompletedAt    *time.Time
}
