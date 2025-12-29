package model

import (
	"time"

	corpinfo "github.com/xaroth/lib-esi-go/esi/get_corporation_public_info"

	"github.com/xaroth/asset-manager/services/db"
)

type Corporation struct {
	ID            int64     `gorm:"primarykey,uniqueIndex"`
	Name          string    `gorm:"not null"`
	Ticker        string    `gorm:"default:"`
	DateFounded   time.Time `gorm:"default:0001-01-01 00:00:00"`
	Description   string    `gorm:"default:"`
	HomeStationID *int64
	MemberCount   int64   `gorm:"default:0"`
	Shares        int64   `gorm:"default:0"`
	TaxRate       float64 `gorm:"default:0.0"`
	URL           string  `gorm:"default:"`
	WarEligible   bool    `gorm:"default:false"`

	CeoID *int64
	Ceo   *Character `gorm:"constraint:OnDelete:SET NULL;"`

	CreatorID *int64
	Creator   *Character `gorm:"constraint:OnDelete:SET NULL;"`

	AllianceID *int64
	Alliance   *Alliance `gorm:"constraint:OnDelete:SET NULL;"`

	FactionID *int64
	Faction   *Faction `gorm:"constraint:OnDelete:SET NULL;"`

	Base
}

func (c *Corporation) UpdateFromPublicInfo(from *corpinfo.Output) {
	c.Name = from.Name
	c.Ticker = from.Ticker
	c.DateFounded = from.DateFounded
	c.Description = from.Description
	c.HomeStationID = from.HomeStationID
	c.MemberCount = from.MemberCount
	c.Shares = from.Shares
	c.TaxRate = from.TaxRate
	c.URL = from.URL
	c.WarEligible = from.WarEligible
	c.FactionID = from.FactionID
	c.CeoID = &from.CeoID
	c.CreatorID = &from.CreatorID
	c.AllianceID = from.AllianceID
	c.FactionID = from.FactionID

	// In some cases ESI returns character ID 1 for the CEO or Creator.
	// Those can be counted as 'no character' and should be ignored.
	if c.CeoID != nil && *c.CeoID == 1 {
		c.CeoID = nil
	}
	if c.CreatorID != nil && *c.CreatorID == 1 {
		c.CreatorID = nil
	}
}

var _ = db.Model[Corporation]()
