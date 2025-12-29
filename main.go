package main

import (
	"context"

	"github.com/xaroth/asset-manager/services/alliance"
	"github.com/xaroth/asset-manager/services/assetmanager"
	"github.com/xaroth/asset-manager/services/auth"
	"github.com/xaroth/asset-manager/services/auth/token"
	"github.com/xaroth/asset-manager/services/character"
	"github.com/xaroth/asset-manager/services/characteraffiliation"
	"github.com/xaroth/asset-manager/services/corporation"
	"github.com/xaroth/asset-manager/services/db"
	"github.com/xaroth/asset-manager/services/esi"
	"github.com/xaroth/asset-manager/services/faction"
	"github.com/xaroth/asset-manager/services/model"
	"github.com/xaroth/asset-manager/services/registry"
	mainwindow "github.com/xaroth/asset-manager/window/main"
)

func main() {
	service := assetmanager.New()

	database := db.NewService(service)
	tokenService := token.NewService(service, database)

	client := esi.NewClient(service)

	// Create service registry
	reg := registry.NewRegistry()

	// Initialize all entity services
	characterSvc := character.NewService(service, database, client, reg)
	characterAffiliationSvc := characteraffiliation.NewService(service, database, client, reg)
	corporationSvc := corporation.NewService(service, database, client, reg)
	allianceSvc := alliance.NewService(service, database, client, reg)
	factionSvc := faction.NewService(service, database, client, reg)

	// Register services with registry
	reg.RegisterCharacter(characterSvc)
	reg.RegisterCharacterAffiliation(characterAffiliationSvc)
	reg.RegisterCorporation(corporationSvc)
	reg.RegisterAlliance(allianceSvc)
	reg.RegisterFaction(factionSvc)

	// Wire up token service to update characters when tokens are updated
	tokenService.OnTokenUpdated(func(ctx context.Context, token model.Token) {
		// Update character public info
		characterSvc.ScheduleUpdate(ctx, token.CharacterID)
		// Update character affiliation
		characterAffiliationSvc.ScheduleUpdate(ctx, token.CharacterID)
	})

	auth.NewService(service, tokenService)

	mainWindow := mainwindow.New(service)

	mainWindow.Show()

	service.Run()
}
