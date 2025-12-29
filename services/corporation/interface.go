package corporation

import (
	"context"

	"gorm.io/gorm"

	"github.com/xaroth/asset-manager/services/model"
)

type CorporationInterface struct {
	gorm.Interface[model.Corporation]
}

func newCorporationInterface(from gorm.Interface[model.Corporation]) *CorporationInterface {
	return &CorporationInterface{
		Interface: from,
	}
}

func (ci *CorporationInterface) EnsureCorporationExists(ctx context.Context, id int64) (*model.Corporation, bool, error) {
	corporations, err := ci.Where("id = ?", id).Find(ctx)
	if err != nil {
		return nil, false, err
	}
	if len(corporations) == 0 {
		corporation := &model.Corporation{
			ID:   id,
			Name: "",
		}
		if err := ci.Create(ctx, corporation); err != nil {
			return nil, false, err
		}
		return corporation, true, nil
	}
	return &corporations[0], false, nil
}

