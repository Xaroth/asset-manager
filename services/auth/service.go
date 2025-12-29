package auth

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/xaroth/asset-manager/services/assetmanager"
	"github.com/xaroth/asset-manager/services/auth/jwx"
	"github.com/xaroth/asset-manager/services/auth/webserver"
	"github.com/xaroth/asset-manager/services/model"
)

var (
	SSODomain       = "login.eveonline.com"
	SSOClientID     = "8cca22b3bb3e4530be0ee85b02eac07d"
	SSOCallbackPort = 45537
	SSOScopes       = []string{}

	SSORefreshMaxTokens = 5
)

type TokenService interface {
	ActiveCount(ctx context.Context) (int64, error)
	MustRefresh(ctx context.Context, max int) ([]model.Token, error)
	Errored(ctx context.Context, token model.Token) error
	Update(ctx context.Context, jwtToken *jwx.EVEToken, accessToken string, refreshToken string) error
}

type AuthService struct {
	app          *assetmanager.Application
	Logger       *slog.Logger
	tokenService TokenService

	client *http.Client

	jwkCache *jwx.Cache

	// Needed for running the OAuth2 flow as a separate window
	window       *application.WebviewWindow
	webserver    *webserver.Server
	pkceVerifier string
	oauthState   string
}

var _ application.ServiceStartup = (*AuthService)(nil)
var _ application.ServiceShutdown = (*AuthService)(nil)

func NewService(app *assetmanager.Application, tokenService TokenService) *AuthService {
	svc := &AuthService{
		app:          app,
		Logger:       app.Logger.WithGroup("auth"),
		tokenService: tokenService,
		client:       &http.Client{},
	}

	svc.webserver = webserver.New(SSOCallbackPort, svc.OAuthCallback)

	app.RegisterService(application.NewServiceWithOptions(svc, application.ServiceOptions{
		Name: "auth",
	}))
	return svc
}

func (a *AuthService) refreshCycle() {
	go func() {
		for range time.Tick(10 * time.Second) {
			func() {
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()

				due, err := a.tokenService.MustRefresh(ctx, SSORefreshMaxTokens)
				if err != nil {
					a.Logger.Error("Failed to get due for refresh", "error", err)
					return
				}
				if len(due) == 0 {
					return
				}

				a.Logger.Info("Tokens due for refresh", "count", len(due))
				for _, token := range due {
					if err := a.refreshToken(ctx, token); err != nil {
						a.Logger.Error("Failed to refresh token", "error", err)
						a.tokenService.Errored(ctx, token)
						continue
					}
					a.Logger.Info("Refreshed token", "character_id", token.CharacterID)
				}
			}()
		}
	}()
}

func (a *AuthService) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	cache, err := jwx.NewCacheFromWellKnown(ctx, SSODomain)
	if err != nil {
		return err
	}

	a.jwkCache = cache

	a.refreshCycle()

	count, err := a.tokenService.ActiveCount(ctx)
	if err != nil {
		a.Logger.Error("Failed to get current token count", "error", err)
		return err
	}

	if count == 0 {
		a.Logger.Info("No tokens found, starting OAuth flow")
		if err := a.StartOAuthFlow(); err != nil {
			a.Logger.Error("Failed to start OAuth flow", "error", err)
			return err
		}
	}

	return nil
}

func (a *AuthService) ServiceShutdown() error {
	if a.jwkCache != nil {
		if err := a.jwkCache.Close(); err != nil {
			return err
		}
	}

	if a.window != nil {
		a.window.Close()
		a.window = nil
	}

	if a.webserver != nil {
		a.webserver.Stop()
		a.webserver = nil
	}

	return nil
}
