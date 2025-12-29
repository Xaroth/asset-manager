package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/xaroth/asset-manager/services/model"
)

var (
	ErrFailedToRefreshToken = errors.New("failed to refresh token")
)

func buildAuthorizationURL(endpoint string, redirectUri string, challenge string, state string) (string, error) {
	baseUrl, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}

	params := url.Values{}
	params.Set("client_id", SSOClientID)
	params.Set("redirect_uri", redirectUri)
	params.Set("response_type", "code")
	params.Set("scope", strings.Join(SSOScopes, " "))
	params.Set("code_challenge", challenge)
	params.Set("code_challenge_method", "S256")
	params.Set("state", state)

	baseUrl.RawQuery = params.Encode()
	return baseUrl.String(), nil
}

func buildExchangeRequest(ctx context.Context, endpoint string, code string, verifier string) (*http.Request, error) {
	body := url.Values{}
	body.Set("grant_type", "authorization_code")
	body.Set("code", code)
	body.Set("client_id", SSOClientID)
	body.Set("code_verifier", verifier)

	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, strings.NewReader(body.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return req, nil
}

func (a *AuthService) StartOAuthFlow() error {
	if a.window != nil {
		a.Logger.Info("Closing existing authorization window")
		a.window.Close()
		a.window = nil
	}
	webserverStarted := false
	if !a.webserver.IsRunning() {
		a.Logger.Info("Starting web server")
		if err := a.webserver.Start(); err != nil {
			a.Logger.Error("Failed to start web server")
			return err
		}
		webserverStarted = true
		a.Logger.Info("Web server started", "port", SSOCallbackPort)
	}

	verifier, challenge, err := generatePKCECodeVerifier()
	if err != nil {
		a.Logger.Error("Failed to generate PKCE code verifier")
		if webserverStarted {
			a.webserver.Stop()
		}
		return err
	}

	state, err := generateRandomString(16)
	if err != nil {
		a.Logger.Error("Failed to generate random string")
		if webserverStarted {
			a.webserver.Stop()
		}
		return err
	}

	a.pkceVerifier = verifier
	a.oauthState = state

	authURL, err := buildAuthorizationURL(
		a.jwkCache.AuthorizationEndpoint,
		fmt.Sprintf("http://localhost:%d/callback", SSOCallbackPort),
		challenge,
		state,
	)
	if err != nil {
		a.Logger.Error("Failed to build authorization URL", "error", err)
		if webserverStarted {
			a.webserver.Stop()
		}
		return err
	}

	a.Logger.Info("Opening authorization window", "host", a.jwkCache.AuthorizationEndpoint, "state", state)
	a.NewAuthorizationWindow(authURL)

	return nil
}

func (a *AuthService) RestartOauthFlow() {
	if err := a.StartOAuthFlow(); err != nil {
		a.Logger.Error("Failed to restart OAuth flow", "error", err)
	}
}

func (a *AuthService) OAuthCallback(code string, state string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	a.Logger.Info("Received OAuth callback")
	if state != a.oauthState {
		a.Logger.Error("State mismatch", "expected", a.oauthState, "received", state)
		a.RestartOauthFlow()
		return
	}

	a.Logger.Info("Exchanging code for token")
	resp, err := a.exchangeCodeForToken(ctx, code)
	if err != nil {
		a.Logger.Error("Failed to exchange code for token", "error", err)
		a.RestartOauthFlow()
		return
	}

	jwtToken, err := a.jwkCache.ValidateToken(resp.AccessToken, SSOClientID)
	if err != nil {
		a.Logger.Error("Failed to validate token", "error", err)
		a.RestartOauthFlow()
		return
	}

	if err := a.tokenService.Update(ctx, jwtToken, resp.AccessToken, resp.RefreshToken); err != nil {
		a.Logger.Error("Failed to update token", "error", err)
		a.RestartOauthFlow()
		return
	}

	a.Logger.Info("Token ingested successfully")

	a.webserver.Stop()
	if a.window != nil {
		a.window.Close()
		a.window = nil
	}
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
}

func (a *AuthService) exchangeCodeForToken(ctx context.Context, code string) (*TokenResponse, error) {
	req, err := buildExchangeRequest(ctx, a.jwkCache.TokenEndpoint, code, a.pkceVerifier)
	if err != nil {
		return nil, err
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var tokenResponse TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResponse); err != nil {
		return nil, err
	}
	return &tokenResponse, nil
}

func buildRefreshRequest(ctx context.Context, endpoint string, refreshToken string) (*http.Request, error) {
	body := url.Values{}
	body.Set("grant_type", "refresh_token")
	body.Set("refresh_token", refreshToken)
	body.Set("client_id", SSOClientID)
	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, strings.NewReader(body.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return req, nil
}

func (a *AuthService) refreshToken(ctx context.Context, token model.Token) error {
	req, err := buildRefreshRequest(ctx, a.jwkCache.TokenEndpoint, token.RefreshToken)
	if err != nil {
		return err
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		a.tokenService.Errored(ctx, token)
		return fmt.Errorf("%w: %d", ErrFailedToRefreshToken, resp.StatusCode)
	}

	var tokenResponse TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResponse); err != nil {
		return err
	}

	jwtToken, err := a.jwkCache.ValidateToken(tokenResponse.AccessToken, SSOClientID)
	if err != nil {
		return err
	}

	if err := a.tokenService.Update(ctx, jwtToken, tokenResponse.AccessToken, tokenResponse.RefreshToken); err != nil {
		return err
	}
	return nil
}
