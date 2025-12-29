package jwx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/lestrrat-go/httprc/v3"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jwt"
)

var (
	errInvalidRequest       = errors.New("invalid request")
	errInvalidResponse      = errors.New("invalid response")
	errUnableToReadResponse = errors.New("unable to read response")

	errInvalidToken = errors.New("invalid token")
)

const (
	wellKnownPath    = "/.well-known/oauth-authorization-server/"
	jwkMinInterval   = 1 * time.Hour
	jwkMaxInterval   = 24 * time.Hour
	jwksFetchTimeout = 1 * time.Second

	jwtAcceptableClockSkew = 5 * time.Second

	AuthorizedPartyKey = "azp"
)

type Cache struct {
	jwk.Set
	ExpectedIssuer        string
	AuthorizationEndpoint string
	TokenEndpoint         string
	RevocationEndpoint    string
	JwksURI               string
	cancel                func()
}

type WellKnownResponse struct {
	JwksURI               string `json:"jwks_uri"`               //nolint:tagliatelle // JSON field name
	AuthorizationEndpoint string `json:"authorization_endpoint"` //nolint:tagliatelle // JSON field name
	TokenEndpoint         string `json:"token_endpoint"`         //nolint:tagliatelle // JSON field name
	RevocationEndpoint    string `json:"revocation_endpoint"`    //nolint:tagliatelle // JSON field name
	Issuer                string `json:"issuer"`                 //nolint:tagliatelle // JSON field name
}

func discoverOAuthAuthorizationServer(ctx context.Context, domain string) (*WellKnownResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, jwksFetchTimeout)
	defer cancel()

	url := fmt.Sprintf("https://%s%s", domain, wellKnownPath)

	client := http.Client{}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, errors.Join(errInvalidRequest, err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, errors.Join(errInvalidResponse, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errInvalidResponse
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errUnableToReadResponse
	}

	var wellKnown WellKnownResponse
	if err = json.Unmarshal(body, &wellKnown); err != nil {
		return nil, errUnableToReadResponse
	}

	return &wellKnown, nil
}

func NewCacheFromWellKnown(ctx context.Context, domain string) (*Cache, error) {
	wellKnown, err := discoverOAuthAuthorizationServer(ctx, domain)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(ctx)
	cache, err := jwk.NewCache(ctx, httprc.NewClient())
	if err != nil {
		cancel()
		return nil, err //nolint:wrapcheck
	}

	err = cache.Register(ctx, wellKnown.JwksURI, jwk.WithMinInterval(jwkMinInterval), jwk.WithMaxInterval(jwkMaxInterval))
	if err != nil {
		cancel()
		return nil, err //nolint:wrapcheck
	}

	set, err := cache.CachedSet(wellKnown.JwksURI)
	if err != nil {
		cancel()
		return nil, err //nolint:wrapcheck
	}

	return &Cache{
		Set:                   set,
		ExpectedIssuer:        wellKnown.Issuer,
		JwksURI:               wellKnown.JwksURI,
		AuthorizationEndpoint: wellKnown.AuthorizationEndpoint,
		TokenEndpoint:         wellKnown.TokenEndpoint,
		RevocationEndpoint:    wellKnown.RevocationEndpoint,
		cancel:                cancel,
	}, nil
}

func (c *Cache) Close() error {
	c.cancel()
	c.Clear()
	return nil
}

func (c *Cache) ValidateToken(data string, audience string) (*EVEToken, error) {
	token, err := jwt.ParseString(data,
		jwt.WithKeySet(c.Set),
		jwt.WithValidate(true),
		jwt.WithVerify(true),

		jwt.WithRequiredClaim(jwt.IssuedAtKey),
		jwt.WithRequiredClaim(jwt.ExpirationKey),
		jwt.WithAcceptableSkew(jwtAcceptableClockSkew),

		jwt.WithAudience(audience),
		jwt.WithIssuer(c.ExpectedIssuer),
	)
	if err != nil {
		return nil, errors.Join(errInvalidToken, err)
	}

	return NewEVEToken(token)
}
