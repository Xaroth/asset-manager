package alliance

import (
	"context"
	"errors"
	"net/http"

	"github.com/wailsapp/wails/v3/pkg/application"
	allianceinfo "github.com/xaroth/lib-esi-go/esi/get_alliance_public_info"
	"github.com/xaroth/lib-esi-go/request"

	"github.com/xaroth/asset-manager/services/assetmanager"
	"github.com/xaroth/asset-manager/services/base"
	"github.com/xaroth/asset-manager/services/db"
	"github.com/xaroth/asset-manager/services/model"
	"github.com/xaroth/asset-manager/services/registry"
)

type Service struct {
	*base.BaseService
	alliance func() *AllianceInterface
}

var _ application.ServiceStartup = (*Service)(nil)
var _ application.ServiceShutdown = (*Service)(nil)
var _ registry.AllianceService = (*Service)(nil)

func NewService(app *assetmanager.Application, database db.Database, client *http.Client, reg *registry.Registry) *Service {
	svc := &Service{
		BaseService: base.NewBaseService(app, client, reg, "alliance"),
		alliance:    db.ModelInterface(database, newAllianceInterface),
	}

	app.RegisterService(application.NewServiceWithOptions(svc, application.ServiceOptions{
		Name: "alliance",
	}))

	return svc
}

func (s *Service) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	go s.processUpdateQueue(ctx)
	return nil
}

func (s *Service) ServiceShutdown() error {
	return nil
}

func (s *Service) Get(ctx context.Context, id int64) (*model.Alliance, error) {
	alliances, err := s.alliance().Where("id = ?", id).Find(ctx)
	if err != nil {
		return nil, err
	}

	var all *model.Alliance
	created := false

	if len(alliances) == 0 {
		all = &model.Alliance{
			ID:   id,
			Name: "",
		}
		if err := s.alliance().Create(ctx, all); err != nil {
			return nil, err
		}
		created = true
	} else {
		all = &alliances[0]
	}

	// Check freshness
	if !created && !base.IsFresh(all.UpdatedAt, base.AllianceUpdateInterval) {
		s.ScheduleUpdate(ctx, id)
		return all, nil
	}

	// If created or stale, fetch immediately
	if !base.IsFresh(all.UpdatedAt, base.AllianceUpdateInterval) {
		if err := s.update(ctx, id); err != nil {
			s.Logger().Error("Error updating alliance", "id", id, "error", err)
			return all, nil
		}
		// Refetch after update
		alliances, err = s.alliance().Where("id = ?", id).Find(ctx)
		if err != nil {
			return all, nil
		}
		if len(alliances) > 0 {
			all = &alliances[0]
		}
	}

	return all, nil
}

func (s *Service) Update(ctx context.Context, id int64) error {
	return s.update(ctx, id)
}

func (s *Service) ScheduleUpdate(ctx context.Context, id int64) {
	s.BaseService.ScheduleUpdate(id)
}

func (s *Service) update(ctx context.Context, id int64) error {
	all, _, err := s.alliance().EnsureAllianceExists(ctx, id)
	if err != nil {
		return err
	}

	resp, err := allianceinfo.GetAlliancePublicInfo(ctx, s.Client(), &allianceinfo.Input{
		AllianceID: all.ID,
	})
	if err != nil {
		if !errors.Is(err, request.ErrNotModified) {
			return err
		}
		if resp != nil && resp.Data != nil {
			all.UpdateFromAlliance(resp.Data)
		}
	} else if resp != nil && resp.Data != nil {
		all.UpdateFromAlliance(resp.Data)
	}

	if _, err := s.alliance().Updates(ctx, *all); err != nil {
		return err
	}

	// Emit event
	s.EmitEvent(registry.EventAllianceUpdated, all.ID, all)

	// Update related entities via registry
	if all.CreatorID != nil {
		if charSvc := s.Registry().Character(); charSvc != nil {
			charSvc.ScheduleUpdate(ctx, *all.CreatorID)
		}
	}
	if all.ExecutorCorporationID != nil {
		if corpSvc := s.Registry().Corporation(); corpSvc != nil {
			corpSvc.ScheduleUpdate(ctx, *all.ExecutorCorporationID)
		}
	}
	if all.CreatorCorporationID != nil {
		if corpSvc := s.Registry().Corporation(); corpSvc != nil {
			corpSvc.ScheduleUpdate(ctx, *all.CreatorCorporationID)
		}
	}
	if all.FactionID != nil {
		if factionSvc := s.Registry().Faction(); factionSvc != nil {
			factionSvc.ScheduleUpdate(ctx, *all.FactionID)
		}
	}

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
				continue
			}

			for _, id := range queue {
				if err := s.update(ctx, id); err != nil {
					s.Logger().Error("Error processing alliance update", "id", id, "error", err)
				}
			}
		}
	}
}

