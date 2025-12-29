package base

import "time"

// Update intervals for different entity types
var (
	CharacterUpdateInterval          = 24 * time.Hour
	CharacterAffiliationUpdateInterval = 24 * time.Hour
	CorporationUpdateInterval        = 24 * time.Hour
	AllianceUpdateInterval           = 24 * time.Hour
	FactionUpdateInterval            = 24 * time.Hour
)

// IsFresh checks if a record is fresh based on its UpdatedAt timestamp
func IsFresh(updatedAt time.Time, interval time.Duration) bool {
	return updatedAt.After(time.Now().Add(-interval))
}

// IsSetFresh checks if a set-based entity is fresh (for future use with Wallet/Assets)
// This would check a separate metadata table
func IsSetFresh(lastUpdated time.Time, interval time.Duration) bool {
	return lastUpdated.After(time.Now().Add(-interval))
}

