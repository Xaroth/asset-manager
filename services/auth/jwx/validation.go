package jwx

import (
	"errors"
	"strconv"
	"strings"

	"github.com/lestrrat-go/jwx/v3/jwt"
)

var (
	errNoSubject          = errors.New("no subject found")
	errInvalidSubject     = errors.New("invalid subject")
	errInvalidSubjectType = errors.New("invalid subject type")
)

const (
	ExpectedSubjectType = "CHARACTER"
	ScopesKey           = "scp"
	NameKey             = "name"
)

func parseTokenSubject(token jwt.Token) (int64, error) {
	subject, ok := token.Subject()
	if !ok {
		return 0, errNoSubject
	}
	parts := strings.Split(subject, ":")
	if len(parts) != 3 {
		return 0, errInvalidSubject
	}

	if parts[0] != ExpectedSubjectType {
		return 0, errInvalidSubjectType
	}
	if parts[1] != "EVE" {
		return 0, errInvalidSubject
	}

	characterID, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		return 0, errInvalidSubject
	}

	return characterID, nil
}

func parseTokenName(token jwt.Token) (string, error) {
	var name string
	if err := token.Get(NameKey, &name); err != nil {
		return "", err
	}
	return name, nil
}

func parseScopes(token jwt.Token) []string {
	var scopesArr []any
	if err := token.Get(ScopesKey, &scopesArr); err == nil {
		scopes := make([]string, len(scopesArr))
		for i, scope := range scopesArr {
			if str, ok := scope.(string); ok {
				scopes[i] = str
				continue
			}
			return []string{}
		}
		return scopes
	}

	var singleScope string
	if err := token.Get(ScopesKey, &singleScope); err == nil {
		return []string{singleScope}
	}

	return []string{}
}
