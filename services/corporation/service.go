package corporation

import (
	"context"
	"errors"
	"net/http"

	"github.com/wailsapp/wails/v3/pkg/application"
	corpinfo "github.com/xaroth/lib-esi-go/esi/get_corporation_public_info"
	"github.com/xaroth/lib-esi-go/request"

	"github.com/xaroth/asset-manager/services/assetmanager"
	"github.com/xaroth/asset-manager/services/base"
	"github.com/xaroth/asset-manager/services/db"
	"github.com/xaroth/asset-manager/services/model"
	"github.com/xaroth/asset-manager/services/registry"
)

type Service struct {
	*base.BaseService
	corporation func() *CorporationInterface
}

var _ application.ServiceStartup = (*Service)(nil)
var _ application.ServiceShutdown = (*Service)(nil)
var _ registry.CorporationService = (*Service)(nil)

func NewService(app *assetmanager.Application, database db.Database, client *http.Client, reg *registry.Registry) *Service {
	svc := &Service{
		BaseService: base.NewBaseService(app, client, reg, "corporation"),
		corporation: db.ModelInterface(database, newCorporationInterface),
	}

	app.RegisterService(application.NewServiceWithOptions(svc, application.ServiceOptions{
		Name: "corporation",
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

func (s *Service) Get(ctx context.Context, id int64) (*model.Corporation, error) {
	corporations, err := s.corporation().Where("id = ?", id).Find(ctx)
	if err != nil {
		return nil, err
	}

	var corp *model.Corporation
	created := false

	if len(corporations) == 0 {
		corp = &model.Corporation{
			ID:   id,
			Name: "",
		}
		if err := s.corporation().Create(ctx, corp); err != nil {
			return nil, err
		}
		created = true
	} else {
		corp = &corporations[0]
	}

	// Check freshness
	if !created && !base.IsFresh(corp.UpdatedAt, base.CorporationUpdateInterval) {
		s.ScheduleUpdate(ctx, id)
		return corp, nil
	}

	// If created or stale, fetch immediately
	if !base.IsFresh(corp.UpdatedAt, base.CorporationUpdateInterval) {
		if err := s.update(ctx, id); err != nil {
			s.Logger().Error("Error updating corporation", "id", id, "error", err)
			return corp, nil
		}
		// Refetch after update
		corporations, err = s.corporation().Where("id = ?", id).Find(ctx)
		if err != nil {
			return corp, nil
		}
		if len(corporations) > 0 {
			corp = &corporations[0]
		}
	}

	return corp, nil
}

func (s *Service) Update(ctx context.Context, id int64) error {
	return s.update(ctx, id)
}

func (s *Service) ScheduleUpdate(ctx context.Context, id int64) {
	s.BaseService.ScheduleUpdate(id)
}

func (s *Service) update(ctx context.Context, id int64) error {
	corp, _, err := s.corporation().EnsureCorporationExists(ctx, id)
	if err != nil {
		return err
	}

	resp, err := corpinfo.GetCorporationPublicInfo(ctx, s.Client(), &corpinfo.Input{
		CorporationID: corp.ID,
	})
	if err != nil {
		if !errors.Is(err, request.ErrNotModified) {
			return err
		}
		if resp != nil && resp.Data != nil {
			corp.UpdateFromPublicInfo(resp.Data)
		}
	} else if resp != nil && resp.Data != nil {
		corp.UpdateFromPublicInfo(resp.Data)
	}

	if _, err := s.corporation().Updates(ctx, *corp); err != nil {
		return err
	}

	// Emit event
	s.EmitEvent(registry.EventCorporationUpdated, corp.ID, corp)

	// Update related entities via registry
	if corp.AllianceID != nil {
		if allianceSvc := s.Registry().Alliance(); allianceSvc != nil {
			allianceSvc.ScheduleUpdate(ctx, *corp.AllianceID)
		}
	}
	if corp.CeoID != nil {
		if charSvc := s.Registry().Character(); charSvc != nil {
			charSvc.ScheduleUpdate(ctx, *corp.CeoID)
		}
	}
	if corp.CreatorID != nil {
		if charSvc := s.Registry().Character(); charSvc != nil {
			charSvc.ScheduleUpdate(ctx, *corp.CreatorID)
		}
	}
	if corp.FactionID != nil {
		if factionSvc := s.Registry().Faction(); factionSvc != nil {
			factionSvc.ScheduleUpdate(ctx, *corp.FactionID)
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
					s.Logger().Error("Error processing corporation update", "id", id, "error", err)
				}
			}
		}
	}
}

