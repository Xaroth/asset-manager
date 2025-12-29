package jwx

import (
	"errors"
	"time"

	"github.com/lestrrat-go/jwx/v3/jwt"
)

var (
	errNoExpiration = errors.New("no expiration found")
)

type EVEToken struct {
	jwt.Token

	CharacterID int64
	Name        string
	Scopes      []string
	ExpiresAt   time.Time
}

func NewEVEToken(token jwt.Token) (*EVEToken, error) {
	characterID, err := parseTokenSubject(token)
	if err != nil {
		return nil, err
	}
	scopes := parseScopes(token)

	name, err := parseTokenName(token)
	if err != nil {
		return nil, err
	}

	expiration, ok := token.Expiration()
	if !ok {
		return nil, errNoExpiration
	}
	return &EVEToken{
		Token:       token,
		CharacterID: characterID,
		Name:        name,
		Scopes:      scopes,
		ExpiresAt:   expiration.UTC(),
	}, nil
}
