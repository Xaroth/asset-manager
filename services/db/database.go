package db

import (
	"context"
	"errors"
	"reflect"
	"sync"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/glebarez/sqlite"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/xaroth/asset-manager/services/assetmanager"
)

var (
	errFailedToConnect = errors.New("failed to connect database")
	errFailedToMigrate = errors.New("failed to migrate database")
	errFailedToClose   = errors.New("failed to close database")
)

type Database interface {
	application.ServiceStartup
	application.ServiceShutdown

	db() *gorm.DB
}

type database struct {
	parent *gorm.DB

	app  *assetmanager.Application
	lock sync.RWMutex

	started bool
}

var models []interface{}

var _ Database = (*database)(nil)

func NewService(app *assetmanager.Application) Database {
	svc := &database{
		app: app,
	}
	app.RegisterService(application.NewService(svc))

	return svc
}

// Marks the struct as a model. These will automatically be migrated when the database is initialized.
func Model[T any]() bool {
	model := new(T)
	if len(models) == 0 {
		models = make([]interface{}, 0)
	}
	models = append(models, model)
	return true
}

type DatabaseService interface {
	db() *gorm.DB
}

// ModelInterface creates a function that returns a new instance of the given interface.
// The `create` argument is used to create a new instance of the interface to allow it to be
// local and extended with additional methods.
func ModelInterface[T any, TInterface gorm.Interface[T]](
	service DatabaseService,
	create func(from gorm.Interface[T]) TInterface,
	opts ...clause.Expression,
) func() TInterface {
	Model[T]()

	return func() TInterface {
		return create(gorm.G[T](service.db(), opts...))
	}
}

func (db *database) db() *gorm.DB {
	return db.parent
}

func migrate(conn *gorm.DB) error {
	uniqueModels := make([]interface{}, 0)
	types := make(map[reflect.Type]bool, 0)
	for _, model := range models {
		typ := reflect.TypeOf(model)
		if _, ok := types[typ.Elem()]; ok {
			continue
		}
		types[typ.Elem()] = true
		uniqueModels = append(uniqueModels, model)
	}

	if err := conn.AutoMigrate(uniqueModels...); err != nil {
		return errors.Join(errFailedToMigrate, err)
	}
	return nil
}

func (db *database) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	db.lock.Lock()
	defer db.lock.Unlock()

	// This is for testing purposes, where we connect to an in-memory database.
	if db.started {
		return nil
	}

	fname := db.app.LocalDataPath("state.sqlite")
	conn, err := gorm.Open(sqlite.Open(fname), &gorm.Config{})
	if err != nil {
		return errors.Join(errFailedToConnect, err)
	}

	if err := migrate(conn); err != nil {
		return err
	}

	db.started = true
	db.parent = conn

	return nil
}

func (db *database) ServiceShutdown() error {
	db.lock.Lock()
	defer db.lock.Unlock()

	conn, err := db.parent.DB()
	if err != nil {
		return errors.Join(errFailedToClose, err)
	}

	if err := conn.Close(); err != nil {
		return errors.Join(errFailedToClose, err)
	}

	db.started = false

	return nil
}
