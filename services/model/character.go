package model

import (
	"time"

	info "github.com/xaroth/lib-esi-go/esi/get_character_public_info"

	"github.com/xaroth/asset-manager/services/db"
)

type Character struct {
	ID             int64     `gorm:"primarykey,uniqueIndex"`
	Name           string    `gorm:"not null"`
	Title          string    `gorm:"default:"`
	Description    string    `gorm:"default:"`
	SecurityStatus float64   `gorm:"default:0.0"`
	Birthday       time.Time `gorm:"default:0001-01-01 00:00:00"`

	Base
}

func (c *Character) UpdateFromPublicInfo(from *info.Output) {
	c.Name = from.Name
	c.Title = from.Title
	c.Description = from.Description
	c.SecurityStatus = from.SecurityStatus
	c.Birthday = from.Birthday
}

var _ = db.Model[Character]()
