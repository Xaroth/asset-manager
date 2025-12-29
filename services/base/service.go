package base

import (
	"log/slog"
	"net/http"
	"sync"

	"github.com/xaroth/asset-manager/services/assetmanager"
	"github.com/xaroth/asset-manager/services/registry"
)

// BaseService provides common functionality for entity services
type BaseService struct {
	app    *assetmanager.Application
	logger *slog.Logger
	client *http.Client
	reg    *registry.Registry

	// Update queue management
	updateQueue   []int64
	updateQueueMu sync.Mutex
	updateWg      sync.WaitGroup
}

// NewBaseService creates a new base service with common dependencies
func NewBaseService(app *assetmanager.Application, client *http.Client, reg *registry.Registry, loggerGroup string) *BaseService {
	return &BaseService{
		app:    app,
		logger: app.Logger.WithGroup(loggerGroup),
		client: client,
		reg:    reg,
	}
}

// App returns the application instance
func (b *BaseService) App() *assetmanager.Application {
	return b.app
}

// Logger returns the logger instance
func (b *BaseService) Logger() *slog.Logger {
	return b.logger
}

// Client returns the HTTP client
func (b *BaseService) Client() *http.Client {
	return b.client
}

// Registry returns the service registry
func (b *BaseService) Registry() *registry.Registry {
	return b.reg
}

// EmitEvent emits an entity update event
func (b *BaseService) EmitEvent(eventName string, id int64, entity interface{}) {
	b.app.Event.Emit(eventName, registry.EntityUpdatedEvent{
		ID:     id,
		Entity: entity,
	})
}

// ScheduleUpdate adds an ID to the update queue
func (b *BaseService) ScheduleUpdate(id int64) {
	b.updateQueueMu.Lock()
	defer b.updateQueueMu.Unlock()

	// Check if already in queue
	for _, queuedID := range b.updateQueue {
		if queuedID == id {
			return
		}
	}

	b.updateQueue = append(b.updateQueue, id)
}

// GetUpdateQueue returns and clears the update queue
func (b *BaseService) GetUpdateQueue() []int64 {
	b.updateQueueMu.Lock()
	defer b.updateQueueMu.Unlock()

	queue := make([]int64, len(b.updateQueue))
	copy(queue, b.updateQueue)
	b.updateQueue = b.updateQueue[:0]
	return queue
}

