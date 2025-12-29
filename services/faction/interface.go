package faction

import (
	"gorm.io/gorm"

	"github.com/xaroth/asset-manager/services/model"
)

type FactionInterface struct {
	gorm.Interface[model.Faction]
}

func newFactionInterface(from gorm.Interface[model.Faction]) *FactionInterface {
	return &FactionInterface{
		Interface: from,
	}
}

