package model

import (
	"time"

	"gorm.io/gorm"

	"github.com/xaroth/asset-manager/services/db"
)

type Token struct {
	gorm.Model

	CharacterID int64
	Character   Character `gorm:"constraint:OnDelete:SET NULL;"`
	Name        string    `gorm:"not null"`

	AccessToken  string    `gorm:"not null"`
	RefreshToken string    `gorm:"not null"`
	ExpiresAt    time.Time `gorm:"not null"`
	Scopes       []string  `gorm:"not null;serializer:json"`
	Valid        bool      `gorm:"not null;default:true"`
	ErrorCount   int       `gorm:"not null;default:0"`
}

var _ = db.Model[Token]()
