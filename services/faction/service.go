package faction

import (
	"context"
	"errors"
	"net/http"

	"github.com/wailsapp/wails/v3/pkg/application"
	factioninfo "github.com/xaroth/lib-esi-go/esi/get_factions"
	"github.com/xaroth/lib-esi-go/request"

	"github.com/xaroth/asset-manager/services/assetmanager"
	"github.com/xaroth/asset-manager/services/base"
	"github.com/xaroth/asset-manager/services/db"
	"github.com/xaroth/asset-manager/services/model"
	"github.com/xaroth/asset-manager/services/registry"
)

type Service struct {
	*base.BaseService
	faction func() *FactionInterface
}

var _ application.ServiceStartup = (*Service)(nil)
var _ application.ServiceShutdown = (*Service)(nil)
var _ registry.FactionService = (*Service)(nil)

func NewService(app *assetmanager.Application, database db.Database, client *http.Client, reg *registry.Registry) *Service {
	svc := &Service{
		BaseService: base.NewBaseService(app, client, reg, "faction"),
		faction:     db.ModelInterface(database, newFactionInterface),
	}

	app.RegisterService(application.NewServiceWithOptions(svc, application.ServiceOptions{
		Name: "faction",
	}))

	return svc
}

func (s *Service) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	go s.processUpdateQueue(ctx)
	// Preload factions on startup
	go func() {
		if err := s.Preload(ctx); err != nil {
			s.Logger().Error("Error preloading factions", "error", err)
		}
	}()
	return nil
}

func (s *Service) ServiceShutdown() error {
	return nil
}

func (s *Service) Get(ctx context.Context, id int64) (*model.Faction, error) {
	factions, err := s.faction().Where("id = ?", id).Find(ctx)
	if err != nil {
		return nil, err
	}

	var faction *model.Faction
	created := false

	if len(factions) == 0 {
		faction = &model.Faction{
			ID:   id,
			Name: "",
		}
		if err := s.faction().Create(ctx, faction); err != nil {
			return nil, err
		}
		created = true
	} else {
		faction = &factions[0]
	}

	// Check freshness
	if !created && !base.IsFresh(faction.UpdatedAt, base.FactionUpdateInterval) {
		s.ScheduleUpdate(ctx, id)
		return faction, nil
	}

	// If created or stale, fetch immediately
	if created || !base.IsFresh(faction.UpdatedAt, base.FactionUpdateInterval) {
		if err := s.update(ctx, id); err != nil {
			s.Logger().Error("Error updating faction", "id", id, "error", err)
			return faction, nil
		}
		// Refetch after update
		factions, err = s.faction().Where("id = ?", id).Find(ctx)
		if err != nil {
			return faction, nil
		}
		if len(factions) > 0 {
			faction = &factions[0]
		}
	}

	return faction, nil
}

func (s *Service) Update(ctx context.Context, id int64) error {
	return s.update(ctx, id)
}

func (s *Service) ScheduleUpdate(ctx context.Context, id int64) {
	s.BaseService.ScheduleUpdate(id)
}

func (s *Service) Preload(ctx context.Context) error {
	factions, err := s.faction().Find(ctx)
	if err != nil {
		return err
	}

	// Check if we need to update
	if len(factions) > 0 && base.IsFresh(factions[0].UpdatedAt, base.FactionUpdateInterval) {
		return nil
	}

	resp, err := factioninfo.GetFactions(ctx, s.Client())
	if err != nil {
		if !errors.Is(err, request.ErrNotModified) {
			return err
		}
	}

	if resp == nil || resp.Data == nil {
		return nil
	}

	// Track corporation IDs that need updating
	corpIDs := make(map[int64]bool)

	// Update or create factions
	for _, data := range resp.Data {
		if data.CorporationID != nil {
			corpIDs[*data.CorporationID] = true
		}
		if data.MilitiaCorporationID != nil {
			corpIDs[*data.MilitiaCorporationID] = true
		}

		// Find existing faction
		found := false
		for i := range factions {
			if factions[i].ID == data.FactionID {
				factions[i].UpdateFromPublicInfo(data)
				if _, err := s.faction().Updates(ctx, factions[i]); err != nil {
					s.Logger().Error("Error updating faction", "id", data.FactionID, "error", err)
				} else {
					s.EmitEvent(registry.EventFactionUpdated, factions[i].ID, &factions[i])
				}
				found = true
				break
			}
		}

		if !found {
			newFaction := &model.Faction{}
			newFaction.UpdateFromPublicInfo(data)
			if err := s.faction().Create(ctx, newFaction); err != nil {
				s.Logger().Error("Error creating faction", "id", data.FactionID, "error", err)
			} else {
				s.EmitEvent(registry.EventFactionUpdated, newFaction.ID, newFaction)
			}
		}
	}

	// Schedule corporation updates
	if corpSvc := s.Registry().Corporation(); corpSvc != nil {
		for corpID := range corpIDs {
			corpSvc.ScheduleUpdate(ctx, corpID)
		}
	}

	return nil
}

func (s *Service) update(ctx context.Context, id int64) error {
	// For individual faction updates, we need to preload all factions
	// since ESI doesn't provide a single-faction endpoint
	return s.Preload(ctx)
}

func (s *Service) processUpdateQueue(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			queue := s.GetUpdateQueue()
			if len(queue) == 0 {
				continue
			}

			// Factions are updated via Preload, so just call that
			if err := s.Preload(ctx); err != nil {
				s.Logger().Error("Error processing faction update", "error", err)
			}
			// Clear the queue since Preload handles all factions
			_ = s.GetUpdateQueue()
		}
	}
}
