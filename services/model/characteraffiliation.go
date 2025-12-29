package model

import (
	affiliation "github.com/xaroth/lib-esi-go/esi/get_character_affiliation"

	"github.com/xaroth/asset-manager/services/db"
)

type CharacterAffiliation struct {
	CharacterID int64 `gorm:"primarykey"`

	CorporationID int64
	Corporation   Corporation `gorm:"constraint:OnDelete:SET NULL;"`

	AllianceID *int64
	Alliance   *Alliance `gorm:"constraint:OnDelete:SET NULL;"`

	FactionID *int64

	Base
}

func (c *CharacterAffiliation) UpdateFromAffiliation(from *affiliation.Output) {
	c.CharacterID = from.CharacterID
	c.CorporationID = from.CorporationID
	c.AllianceID = from.AllianceID
	c.FactionID = from.FactionID
}

var _ = db.Model[CharacterAffiliation]()

