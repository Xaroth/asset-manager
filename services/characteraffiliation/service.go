package characteraffiliation

import (
	"context"
	"errors"
	"net/http"

	"github.com/wailsapp/wails/v3/pkg/application"
	affiliation "github.com/xaroth/lib-esi-go/esi/get_character_affiliation"
	"github.com/xaroth/lib-esi-go/request"

	"github.com/xaroth/asset-manager/services/assetmanager"
	"github.com/xaroth/asset-manager/services/base"
	"github.com/xaroth/asset-manager/services/db"
	"github.com/xaroth/asset-manager/services/model"
	"github.com/xaroth/asset-manager/services/registry"
)

type Service struct {
	*base.BaseService
	affiliation func() *CharacterAffiliationInterface
}

var _ application.ServiceStartup = (*Service)(nil)
var _ application.ServiceShutdown = (*Service)(nil)
var _ registry.CharacterAffiliationService = (*Service)(nil)

func NewService(app *assetmanager.Application, database db.Database, client *http.Client, reg *registry.Registry) *Service {
	svc := &Service{
		BaseService: base.NewBaseService(app, client, reg, "characteraffiliation"),
		affiliation: db.ModelInterface(database, newCharacterAffiliationInterface),
	}

	app.RegisterService(application.NewServiceWithOptions(svc, application.ServiceOptions{
		Name: "characteraffiliation",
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

func (s *Service) Get(ctx context.Context, id int64) (*model.CharacterAffiliation, error) {
	affiliations, err := s.affiliation().Where("character_id = ?", id).Find(ctx)
	if err != nil {
		return nil, err
	}

	var aff *model.CharacterAffiliation
	created := false

	if len(affiliations) == 0 {
		// Create placeholder
		aff = &model.CharacterAffiliation{
			CharacterID: id,
		}
		if err := s.affiliation().Create(ctx, aff); err != nil {
			return nil, err
		}
		created = true
	} else {
		aff = &affiliations[0]
	}

	// Check freshness
	if !created && !base.IsFresh(aff.UpdatedAt, base.CharacterAffiliationUpdateInterval) {
		// Schedule async update
		s.ScheduleUpdate(ctx, id)
		return aff, nil
	}

	// If created or stale, fetch immediately
	if created || !base.IsFresh(aff.UpdatedAt, base.CharacterAffiliationUpdateInterval) {
		if err := s.update(ctx, id); err != nil {
			// Return cached data even if update fails
			s.Logger().Error("Error updating character affiliation", "id", id, "error", err)
			return aff, nil
		}
		// Refetch after update
		affiliations, err = s.affiliation().Where("character_id = ?", id).Find(ctx)
		if err != nil {
			return aff, nil
		}
		if len(affiliations) > 0 {
			aff = &affiliations[0]
		}
	}

	return aff, nil
}

func (s *Service) GetBatch(ctx context.Context, ids []int64) ([]*model.CharacterAffiliation, error) {
	if len(ids) == 0 {
		return []*model.CharacterAffiliation{}, nil
	}

	// Fetch from DB
	affiliations, err := s.affiliation().Where("character_id IN ?", ids).Find(ctx)
	if err != nil {
		return nil, err
	}

	// Create map of existing affiliations
	affMap := make(map[int64]*model.CharacterAffiliation)
	for i := range affiliations {
		affMap[affiliations[i].CharacterID] = &affiliations[i]
	}

	// Check which ones need updating
	var toUpdate []int64
	var result []*model.CharacterAffiliation

	for _, id := range ids {
		if aff, exists := affMap[id]; exists {
			if base.IsFresh(aff.UpdatedAt, base.CharacterAffiliationUpdateInterval) {
				result = append(result, aff)
			} else {
				toUpdate = append(toUpdate, id)
				result = append(result, aff) // Return stale data
			}
		} else {
			// Create placeholder
			aff = &model.CharacterAffiliation{
				CharacterID: id,
			}
			if err := s.affiliation().Create(ctx, aff); err != nil {
				return nil, err
			}
			result = append(result, aff)
			toUpdate = append(toUpdate, id)
		}
	}

	// Schedule batch update if needed
	if len(toUpdate) > 0 {
		go func() {
			_ = s.UpdateBatch(ctx, toUpdate)
		}()
	}

	return result, nil
}

func (s *Service) Update(ctx context.Context, id int64) error {
	return s.update(ctx, id)
}

func (s *Service) UpdateBatch(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}

	// Fetch from ESI (batch API call)
	resp, err := affiliation.GetCharacterAffiliation(ctx, s.Client(), &affiliation.Input{
		CharacterIDs: ids,
	})
	if err != nil {
		if !errors.Is(err, request.ErrNotModified) {
			return err
		}
	}

	if resp == nil || resp.Data == nil {
		return nil
	}

	// Update each affiliation
	for _, affData := range resp.Data {
		aff, _, err := s.affiliation().EnsureCharacterAffiliationExists(ctx, affData.CharacterID)
		if err != nil {
			s.Logger().Error("Error ensuring character affiliation exists", "id", affData.CharacterID, "error", err)
			continue
		}

		aff.UpdateFromAffiliation(affData)

		if _, err := s.affiliation().Updates(ctx, *aff); err != nil {
			s.Logger().Error("Error updating character affiliation", "id", affData.CharacterID, "error", err)
			continue
		}

		// Emit event
		s.EmitEvent(registry.EventCharacterAffiliationUpdated, aff.CharacterID, aff)

		// Update related entities via registry
		if aff.CorporationID > 0 {
			if corpSvc := s.Registry().Corporation(); corpSvc != nil {
				corpSvc.ScheduleUpdate(ctx, aff.CorporationID)
			}
		}
		if aff.AllianceID != nil {
			if allianceSvc := s.Registry().Alliance(); allianceSvc != nil {
				allianceSvc.ScheduleUpdate(ctx, *aff.AllianceID)
			}
		}
		if aff.FactionID != nil {
			if factionSvc := s.Registry().Faction(); factionSvc != nil {
				factionSvc.ScheduleUpdate(ctx, *aff.FactionID)
			}
		}
	}

	return nil
}

func (s *Service) ScheduleUpdate(ctx context.Context, id int64) {
	s.BaseService.ScheduleUpdate(id)
}

func (s *Service) update(ctx context.Context, id int64) error {
	aff, _, err := s.affiliation().EnsureCharacterAffiliationExists(ctx, id)
	if err != nil {
		return err
	}

	resp, err := affiliation.GetCharacterAffiliation(ctx, s.Client(), &affiliation.Input{
		CharacterIDs: []int64{id},
	})
	if err != nil {
		if !errors.Is(err, request.ErrNotModified) {
			return err
		}
	}

	if resp != nil && resp.Data != nil && len(resp.Data) > 0 {
		for _, affData := range resp.Data {
			if affData.CharacterID == id {
				aff.UpdateFromAffiliation(affData)
				break
			}
		}
	}

	if _, err := s.affiliation().Updates(ctx, *aff); err != nil {
		return err
	}

	// Emit event
	s.EmitEvent(registry.EventCharacterAffiliationUpdated, aff.CharacterID, aff)

	// Update related entities via registry
	if aff.CorporationID > 0 {
		if corpSvc := s.Registry().Corporation(); corpSvc != nil {
			corpSvc.ScheduleUpdate(ctx, aff.CorporationID)
		}
	}
	if aff.AllianceID != nil {
		if allianceSvc := s.Registry().Alliance(); allianceSvc != nil {
			allianceSvc.ScheduleUpdate(ctx, *aff.AllianceID)
		}
	}
	if aff.FactionID != nil {
		if factionSvc := s.Registry().Faction(); factionSvc != nil {
			factionSvc.ScheduleUpdate(ctx, *aff.FactionID)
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
				// No updates, wait a bit
				continue
			}

			// Process updates in batches
			batchSize := 100 // ESI allows up to 1000, but we'll use 100 for safety
			for i := 0; i < len(queue); i += batchSize {
				end := i + batchSize
				if end > len(queue) {
					end = len(queue)
				}
				batch := queue[i:end]
				if err := s.UpdateBatch(ctx, batch); err != nil {
					s.Logger().Error("Error processing character affiliation batch update", "error", err)
				}
			}
		}
	}
}

