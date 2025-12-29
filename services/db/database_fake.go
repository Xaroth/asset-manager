package db

import (
	"context"

	"github.com/glebarez/sqlite"
	"github.com/wailsapp/wails/v3/pkg/application"
	"gorm.io/gorm"
)

type fakeDatabase struct {
	*database
}

func NewFakeDatabase() Database {
	return &fakeDatabase{
		database: &database{
			app: nil,
		},
	}
}

func (db *fakeDatabase) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	conn, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		return err
	}

	if err := migrate(conn); err != nil {
		return err
	}

	db.parent = conn
	return nil
}
