package character

import (
	"context"

	"gorm.io/gorm"

	"github.com/xaroth/asset-manager/services/model"
)

type CharacterInterface struct {
	gorm.Interface[model.Character]
}

func newCharacterInterface(from gorm.Interface[model.Character]) *CharacterInterface {
	return &CharacterInterface{
		Interface: from,
	}
}

func (ci *CharacterInterface) EnsureCharacterExists(ctx context.Context, id int64, fallbackName string) (*model.Character, bool, error) {
	characters, err := ci.Where("id = ?", id).Find(ctx)
	if err != nil {
		return nil, false, err
	}
	if len(characters) == 0 {
		character := &model.Character{
			ID:   id,
			Name: fallbackName,
		}
		if err := ci.Create(ctx, character); err != nil {
			return nil, false, err
		}
		return character, true, nil
	}
	return &characters[0], false, nil
}

