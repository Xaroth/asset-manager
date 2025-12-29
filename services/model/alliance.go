package model

import (
	"time"

	allianceinfo "github.com/xaroth/lib-esi-go/esi/get_alliance_public_info"

	"github.com/xaroth/asset-manager/services/db"
)

type Alliance struct {
	ID          int64     `gorm:"primarykey,uniqueIndex"`
	Name        string    `gorm:"default:"`
	Ticker      string    `gorm:"default:"`
	DateFounded time.Time `gorm:"default:0001-01-01 00:00:00"`

	CreatorCorporationID *int64
	CreatorCorporation   *Corporation `gorm:"constraint:OnDelete:SET NULL;"`

	CreatorID *int64
	Creator   *Character `gorm:"constraint:OnDelete:SET NULL;"`

	ExecutorCorporationID *int64
	ExecutorCorporation   *Corporation `gorm:"constraint:OnDelete:SET NULL;"`

	FactionID *int64
	Faction   *Faction `gorm:"constraint:OnDelete:SET NULL;"`

	Base
}

func (a *Alliance) UpdateFromAlliance(from *allianceinfo.Output) {
	a.Name = from.Name
	a.Ticker = from.Ticker
	a.DateFounded = from.DateFounded
	a.CreatorCorporationID = &from.CreatorCorporationID
	a.CreatorID = &from.CreatorID
	a.ExecutorCorporationID = from.ExecutorCorporationID
	a.FactionID = from.FactionID
}

var _ = db.Model[Alliance]()
