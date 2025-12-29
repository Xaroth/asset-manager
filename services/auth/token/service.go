package token

import (
	"context"

	"gorm.io/datatypes"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/xaroth/asset-manager/services/assetmanager"
	"github.com/xaroth/asset-manager/services/auth/jwx"
	"github.com/xaroth/asset-manager/services/db"
	"github.com/xaroth/asset-manager/services/model"
)

type TokenService struct {
	app   *assetmanager.Application
	query func() *TokenInterface

	onTokenUpdated []func(ctx context.Context, token model.Token)
	onTokenAdded   []func(ctx context.Context, token model.Token)
}

func NewService(app *assetmanager.Application, database db.Database) *TokenService {
	svc := &TokenService{
		query: db.ModelInterface(database, newInterface),

		onTokenUpdated: make([]func(ctx context.Context, token model.Token), 0),
		onTokenAdded:   make([]func(ctx context.Context, token model.Token), 0),
	}
	app.RegisterService(application.NewService(svc))
	return svc
}

func (s *TokenService) CurrentCount(ctx context.Context) (int64, error) {
	return s.query().Count(ctx, "character_id")
}

func (s *TokenService) ActiveCount(ctx context.Context) (int64, error) {
	return s.query().Where("valid = ?", true).Count(ctx, "character_id")
}

func (s *TokenService) Update(ctx context.Context, jwtToken *jwx.EVEToken, accessToken string, refreshToken string) error {
	dbToken, err := s.query().ForCharacter(ctx, jwtToken.CharacterID)
	if err != nil {
		return err
	}
	if dbToken == nil {
		dbToken = &model.Token{
			CharacterID:  jwtToken.CharacterID,
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			Name:         jwtToken.Name,
			ExpiresAt:    jwtToken.ExpiresAt,
			Scopes:       datatypes.JSONSlice[string](jwtToken.Scopes),
			ErrorCount:   0,
			Valid:        true,
		}
		if err := s.query().Create(ctx, dbToken); err != nil {
			return err
		}

		for _, callback := range s.onTokenAdded {
			callback(ctx, *dbToken)
		}
		// This will also trigger the onTokenUpdated callback
	} else {
		dbToken.AccessToken = accessToken
		dbToken.RefreshToken = refreshToken
		dbToken.Name = jwtToken.Name
		dbToken.ExpiresAt = jwtToken.ExpiresAt
		dbToken.Scopes = datatypes.JSONSlice[string](jwtToken.Scopes)
		dbToken.Valid = true
		dbToken.ErrorCount = 0
		if _, err := s.query().Updates(ctx, *dbToken); err != nil {
			return err
		}
	}

	for _, callback := range s.onTokenUpdated {
		callback(ctx, *dbToken)
	}
	return nil
}

func (s *TokenService) OnTokenUpdated(callback func(ctx context.Context, token model.Token)) {
	s.onTokenUpdated = append(s.onTokenUpdated, callback)
}

func (s *TokenService) OnTokenAdded(callback func(ctx context.Context, token model.Token)) {
	s.onTokenAdded = append(s.onTokenAdded, callback)
}

func (s *TokenService) MustRefresh(ctx context.Context, max int) ([]model.Token, error) {
	return s.query().MustRefresh(ctx, max)
}

func (s *TokenService) Errored(ctx context.Context, token model.Token) error {
	token.ErrorCount++
	if token.ErrorCount > 3 {
		token.Valid = false
	}
	if _, err := s.query().Updates(ctx, token); err != nil {
		return err
	}
	return nil
}
