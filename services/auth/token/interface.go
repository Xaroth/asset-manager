package token

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/xaroth/asset-manager/services/model"
)

type TokenInterface struct {
	gorm.Interface[model.Token]
}

func newInterface(from gorm.Interface[model.Token]) *TokenInterface {
	return &TokenInterface{
		Interface: from,
	}
}

func (ti *TokenInterface) ForCharacter(ctx context.Context, characterID int64) (*model.Token, error) {
	found, err := ti.Where("character_id = ?", characterID).Limit(1).Find(ctx)
	if err != nil {
		return nil, err
	}
	if len(found) == 0 {
		return nil, nil
	}
	return &found[0], nil
}

func (ti *TokenInterface) MustRefresh(ctx context.Context, max int) ([]model.Token, error) {
	cutoff := time.Now().Add(time.Minute).UTC()
	query := ti.Where("valid = ? AND expires_at < ?", true, cutoff).Order("expires_at ASC")

	if max > 0 {
		query = query.Limit(max)
	}

	return query.Find(ctx)
}
