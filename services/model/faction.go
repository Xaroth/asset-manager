package model

import (
	factioninfo "github.com/xaroth/lib-esi-go/esi/get_factions"

	"github.com/xaroth/asset-manager/services/db"
)

type Faction struct {
	ID   int64  `gorm:"primarykey"`
	Name string `gorm:"not null"`

	Description string `gorm:"default:"`

	CorporationID *int64
	Corporation   Corporation `gorm:"constraint:OnDelete:SET NULL;"`

	IsUnique             bool `gorm:"default:false"`
	MilitiaCorporationID *int64
	MilitiaCorporation   Corporation `gorm:"constraint:OnDelete:SET NULL;"`

	SizeFactor float64 `gorm:"default:0.0"`

	SolarSystemID *int64

	StationCount       int64 `gorm:"default:0"`
	StationSystemCount int64 `gorm:"default:0"`

	Base
}

func (f *Faction) UpdateFromPublicInfo(from *factioninfo.Output) {
	f.ID = from.FactionID
	f.Name = from.Name
	f.Description = from.Description
	f.CorporationID = from.CorporationID
	f.IsUnique = from.IsUnique
	f.MilitiaCorporationID = from.MilitiaCorporationID
	f.SizeFactor = from.SizeFactor
	f.SolarSystemID = from.SolarSystemID
	f.StationCount = from.StationCount
	f.StationSystemCount = from.StationSystemCount
}

var _ = db.Model[Faction]()
