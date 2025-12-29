package alliance

import (
	"context"

	"gorm.io/gorm"

	"github.com/xaroth/asset-manager/services/model"
)

type AllianceInterface struct {
	gorm.Interface[model.Alliance]
}

func newAllianceInterface(from gorm.Interface[model.Alliance]) *AllianceInterface {
	return &AllianceInterface{
		Interface: from,
	}
}

func (ci *AllianceInterface) EnsureAllianceExists(ctx context.Context, id int64) (*model.Alliance, bool, error) {
	alliances, err := ci.Where("id = ?", id).Find(ctx)
	if err != nil {
		return nil, false, err
	}
	if len(alliances) == 0 {
		alliance := &model.Alliance{
			ID:   id,
			Name: "",
		}
		if err := ci.Create(ctx, alliance); err != nil {
			return nil, false, err
		}
		return alliance, true, nil
	}
	return &alliances[0], false, nil
}

