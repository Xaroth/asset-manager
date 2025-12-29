package character

import (
	"context"
	"errors"
	"net/http"

	"github.com/wailsapp/wails/v3/pkg/application"
	info "github.com/xaroth/lib-esi-go/esi/get_character_public_info"
	"github.com/xaroth/lib-esi-go/request"

	"github.com/xaroth/asset-manager/services/assetmanager"
	"github.com/xaroth/asset-manager/services/base"
	"github.com/xaroth/asset-manager/services/db"
	"github.com/xaroth/asset-manager/services/model"
	"github.com/xaroth/asset-manager/services/registry"
)

type Service struct {
	*base.BaseService
	character func() *CharacterInterface
}

var _ application.ServiceStartup = (*Service)(nil)
var _ application.ServiceShutdown = (*Service)(nil)
var _ registry.CharacterService = (*Service)(nil)

func NewService(app *assetmanager.Application, database db.Database, client *http.Client, reg *registry.Registry) *Service {
	svc := &Service{
		BaseService: base.NewBaseService(app, client, reg, "character"),
		character:   db.ModelInterface(database, newCharacterInterface),
	}

	app.RegisterService(application.NewServiceWithOptions(svc, application.ServiceOptions{
		Name: "character",
	}))

	return svc
}

func (s *Service) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	// Start background update processor
	go s.processUpdateQueue(ctx)
	return nil
}

func (s *Service) ServiceShutdown() error {
	return nil
}

func (s *Service) Get(ctx context.Context, id int64) (*model.Character, error) {
	characters, err := s.character().Where("id = ?", id).Find(ctx)
	if err != nil {
		return nil, err
	}

	var character *model.Character
	created := false

	if len(characters) == 0 {
		// Create placeholder
		character = &model.Character{
			ID:   id,
			Name: "Unknown Character",
		}
		if err := s.character().Create(ctx, character); err != nil {
			return nil, err
		}
		created = true
	} else {
		character = &characters[0]
	}

	// Check freshness
	if !created && !base.IsFresh(character.UpdatedAt, base.CharacterUpdateInterval) {
		// Schedule async update
		s.ScheduleUpdate(ctx, id)
		return character, nil
	}

	// If created or stale, fetch immediately
	if !base.IsFresh(character.UpdatedAt, base.CharacterUpdateInterval) {
		if err := s.update(ctx, id); err != nil {
			// Return cached data even if update fails
			s.Logger().Error("Error updating character", "id", id, "error", err)
			return character, nil
		}
		// Refetch after update
		characters, err = s.character().Where("id = ?", id).Find(ctx)
		if err != nil {
			return character, nil
		}
		if len(characters) > 0 {
			character = &characters[0]
		}
	}

	return character, nil
}

func (s *Service) Update(ctx context.Context, id int64) error {
	return s.update(ctx, id)
}

func (s *Service) ScheduleUpdate(ctx context.Context, id int64) {
	s.BaseService.ScheduleUpdate(id)
}

func (s *Service) update(ctx context.Context, id int64) error {
	character, _, err := s.character().EnsureCharacterExists(ctx, id, "Unknown Character")
	if err != nil {
		return err
	}

	resp, err := info.GetCharacterPublicInfo(ctx, s.Client(), &info.Input{
		CharacterID: character.ID,
	})
	if err != nil {
		if !errors.Is(err, request.ErrNotModified) {
			return err
		}
		// Not modified, but we still have the data
		if resp != nil && resp.Data != nil {
			character.UpdateFromPublicInfo(resp.Data)
		}
	} else if resp != nil && resp.Data != nil {
		character.UpdateFromPublicInfo(resp.Data)
	}

	if _, err := s.character().Updates(ctx, *character); err != nil {
		return err
	}

	// Emit event
	s.EmitEvent(registry.EventCharacterUpdated, character.ID, character)

	return nil
}

func (s *Service) processUpdateQueue(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			queue := s.GetUpdateQueue()
			if len(queue) == 0 {
				// No updates, wait a bit
				continue
			}

			// Process updates one at a time
			for _, id := range queue {
				if err := s.update(ctx, id); err != nil {
					s.Logger().Error("Error processing character update", "id", id, "error", err)
				}
			}
		}
	}
}

