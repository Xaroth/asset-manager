package webserver

import (
	"errors"
	"fmt"
	"net/http"
	"sync"
)

var (
	errAlreadyRunning = errors.New("server already running")
)

type Callback func(code string, state string)

type Server struct {
	port     int
	callback Callback

	cancel  func()
	running bool
	server  *http.Server
	mu      sync.Mutex
}

var _ http.Handler = (*Server)(nil)

func New(port int, callback Callback) *Server {
	return &Server{
		port:     port,
		callback: callback,
	}
}

func (ws *Server) IsRunning() bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	return ws.running
}

func (ws *Server) Start() error {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	if ws.server != nil || ws.running {
		return errAlreadyRunning
	}

	ws.running = true
	ws.server = &http.Server{
		Addr:    fmt.Sprintf(":%d", ws.port),
		Handler: ws,
	}

	go func() {
		ws.server.ListenAndServe()
	}()
	return nil
}

func (ws *Server) Stop() {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	if ws.server == nil || !ws.running {
		return
	}

	ws.server.Close()
	ws.server = nil
	ws.running = false
}

func (ws *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")
	if code == "" || state == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Authentication successful"))

	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}

	ws.callback(code, state)
}
