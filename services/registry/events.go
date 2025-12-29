package registry

// Event name constants for entity updates
const (
	EventCharacterUpdated          = "entity:character:updated"
	EventCharacterAffiliationUpdated = "entity:characteraffiliation:updated"
	EventCorporationUpdated        = "entity:corporation:updated"
	EventAllianceUpdated           = "entity:alliance:updated"
	EventFactionUpdated            = "entity:faction:updated"
)

// EntityUpdatedEvent represents an event emitted when an entity is updated
type EntityUpdatedEvent struct {
	ID     int64       `json:"id"`
	Entity interface{} `json:"entity"`
}

