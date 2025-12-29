package registry

import (
	"context"

	"github.com/xaroth/asset-manager/services/model"
)

// CharacterService interface for character public info management
type CharacterService interface {
	Get(ctx context.Context, id int64) (*model.Character, error)
	Update(ctx context.Context, id int64) error
	ScheduleUpdate(ctx context.Context, id int64)
}

// CharacterAffiliationService interface for character affiliation management
type CharacterAffiliationService interface {
	Get(ctx context.Context, id int64) (*model.CharacterAffiliation, error)
	GetBatch(ctx context.Context, ids []int64) ([]*model.CharacterAffiliation, error)
	Update(ctx context.Context, id int64) error
	UpdateBatch(ctx context.Context, ids []int64) error
	ScheduleUpdate(ctx context.Context, id int64)
}

// CorporationService interface for corporation management
type CorporationService interface {
	Get(ctx context.Context, id int64) (*model.Corporation, error)
	Update(ctx context.Context, id int64) error
	ScheduleUpdate(ctx context.Context, id int64)
}

// AllianceService interface for alliance management
type AllianceService interface {
	Get(ctx context.Context, id int64) (*model.Alliance, error)
	Update(ctx context.Context, id int64) error
	ScheduleUpdate(ctx context.Context, id int64)
}

// FactionService interface for faction management
type FactionService interface {
	Get(ctx context.Context, id int64) (*model.Faction, error)
	Update(ctx context.Context, id int64) error
	ScheduleUpdate(ctx context.Context, id int64)
	Preload(ctx context.Context) error
}

// Registry holds references to all entity services
type Registry struct {
	character          CharacterService
	characterAffiliation CharacterAffiliationService
	corporation        CorporationService
	alliance           AllianceService
	faction            FactionService
}

// NewRegistry creates a new service registry
func NewRegistry() *Registry {
	return &Registry{}
}

// RegisterCharacter registers the character service
func (r *Registry) RegisterCharacter(svc CharacterService) {
	r.character = svc
}

// RegisterCharacterAffiliation registers the character affiliation service
func (r *Registry) RegisterCharacterAffiliation(svc CharacterAffiliationService) {
	r.characterAffiliation = svc
}

// RegisterCorporation registers the corporation service
func (r *Registry) RegisterCorporation(svc CorporationService) {
	r.corporation = svc
}

// RegisterAlliance registers the alliance service
func (r *Registry) RegisterAlliance(svc AllianceService) {
	r.alliance = svc
}

// RegisterFaction registers the faction service
func (r *Registry) RegisterFaction(svc FactionService) {
	r.faction = svc
}

// Character returns the character service
func (r *Registry) Character() CharacterService {
	return r.character
}

// CharacterAffiliation returns the character affiliation service
func (r *Registry) CharacterAffiliation() CharacterAffiliationService {
	return r.characterAffiliation
}

// Corporation returns the corporation service
func (r *Registry) Corporation() CorporationService {
	return r.corporation
}

// Alliance returns the alliance service
func (r *Registry) Alliance() AllianceService {
	return r.alliance
}

// Faction returns the faction service
func (r *Registry) Faction() FactionService {
	return r.faction
}

