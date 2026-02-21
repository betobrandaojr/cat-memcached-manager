package api

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/betobrandaojr/cat-memcached-manager/internal/config"
	"github.com/betobrandaojr/cat-memcached-manager/internal/memcached"
	"github.com/betobrandaojr/cat-memcached-manager/web"

	"github.com/gorilla/mux"
)

type App struct {
	Router *mux.Router
	Client *memcached.Client
	Config *config.Config
}

func NewApp(cfg *config.Config) *App {
	a := &App{
		Router: mux.NewRouter(),
		Config: cfg,
	}
	a.setupRoutes()
	return a
}

func (a *App) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Printf("STARTED %s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
		log.Printf("COMPLETED %s %s in %v", r.Method, r.URL.Path, time.Since(start))
	})
}

func (a *App) setupRoutes() {
	a.Router.Use(a.loggingMiddleware)
	api := a.Router.PathPrefix("/api").Subrouter()
	api.HandleFunc("/connect", a.handleConnect).Methods("POST")
	api.HandleFunc("/disconnect", a.handleDisconnect).Methods("POST")
	api.HandleFunc("/keys", a.handleListKeys).Methods("GET")
	api.HandleFunc("/key/{key}", a.handleGetKey).Methods("GET")
	api.HandleFunc("/key", a.handleSetKey).Methods("POST")
	api.HandleFunc("/key/{key}", a.handleDeleteKey).Methods("DELETE")

	// Serve static files
	// web.Content has "static/..." at root. URL /static/ should map to static/ folder in FS.
	// We use fs.Sub to get the root.
	// Actually, web.Content contains "static" and "templates" directories at the top level.
	// So http.FileServer(http.FS(web.Content)) serves "/" -> shows static/ and templates/.
	// We want /static/css/style.css to map to static/css/style.css.
	// So we don't need StripPrefix if we point to the root FS and the URL path matches the directory structure.
	a.Router.PathPrefix("/static/").Handler(http.FileServer(http.FS(web.Content)))
	a.Router.PathPrefix("/").HandlerFunc(a.handleServeFrontend)
}

func (a *App) handleServeFrontend(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" || r.URL.Path == "/index.html" || r.URL.Path == "/dashboard" {
		tmpl, err := template.ParseFS(web.Content,
			"templates/layout.html",
			"templates/index.html",
			"templates/components/*.html",
		)
		if err != nil {
			http.Error(w, fmt.Sprintf("Template parse error: %v", err), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html")
		if err := tmpl.ExecuteTemplate(w, "layout", nil); err != nil {
			http.Error(w, fmt.Sprintf("Template execute error: %v", err), http.StatusInternalServerError)
		}
		return
	}
	http.NotFound(w, r)
}

type ConnectRequest struct {
	Address string `json:"address"`
}

func (a *App) handleConnect(w http.ResponseWriter, r *http.Request) {
	var req ConnectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	client, err := memcached.NewClient(req.Address, a.Config)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to connect: %v", err), http.StatusInternalServerError)
		return
	}

	// In a real app, store client in session or map by user/token.
	// global for single user demo:
	a.Client = client

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "connected"})
}

func (a *App) handleDisconnect(w http.ResponseWriter, r *http.Request) {
	a.Client = nil
	w.WriteHeader(http.StatusOK)
}

func (a *App) handleListKeys(w http.ResponseWriter, r *http.Request) {
	if a.Client == nil {
		http.Error(w, "Not connected", http.StatusUnauthorized)
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	pattern := r.URL.Query().Get("search")

	if limit == 0 {
		limit = 10
	}

	items, total, err := a.Client.ListKeys(pattern, limit, offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"items": items,
		"total": total,
	})
}

func (a *App) handleGetKey(w http.ResponseWriter, r *http.Request) {
	if a.Client == nil {
		http.Error(w, "Not connected", http.StatusUnauthorized)
		return
	}
	vars := mux.Vars(r)
	key := vars["key"]

	item, err := a.Client.GetKey(key)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(item)
}

type SetKeyRequest struct {
	Key        string      `json:"key"`
	Value      interface{} `json:"value"`
	Expiration int32       `json:"expiration"`
}

func (a *App) handleSetKey(w http.ResponseWriter, r *http.Request) {
	if a.Client == nil {
		http.Error(w, "Not connected", http.StatusUnauthorized)
		return
	}

	var req SetKeyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := a.Client.SetKey(req.Key, req.Value, req.Expiration); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (a *App) handleDeleteKey(w http.ResponseWriter, r *http.Request) {
	if a.Client == nil {
		http.Error(w, "Not connected", http.StatusUnauthorized)
		return
	}
	vars := mux.Vars(r)
	key := vars["key"]

	if err := a.Client.DeleteKey(key); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
