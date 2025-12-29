package characteraffiliation

import (
	"context"

	"gorm.io/gorm"

	"github.com/xaroth/asset-manager/services/model"
)

type CharacterAffiliationInterface struct {
	gorm.Interface[model.CharacterAffiliation]
}

func newCharacterAffiliationInterface(from gorm.Interface[model.CharacterAffiliation]) *CharacterAffiliationInterface {
	return &CharacterAffiliationInterface{
		Interface: from,
	}
}

func (ci *CharacterAffiliationInterface) EnsureCharacterAffiliationExists(ctx context.Context, id int64) (*model.CharacterAffiliation, bool, error) {
	affiliations, err := ci.Where("character_id = ?", id).Find(ctx)
	if err != nil {
		return nil, false, err
	}
	if len(affiliations) == 0 {
		affiliation := &model.CharacterAffiliation{
			CharacterID: id,
		}
		if err := ci.Create(ctx, affiliation); err != nil {
			return nil, false, err
		}
		return affiliation, true, nil
	}
	return &affiliations[0], false, nil
}

