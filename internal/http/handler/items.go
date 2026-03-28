package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"frame3/internal/config"
	"frame3/internal/store"
)

type API struct {
	mode string
	repo *store.MemoryStore
}

func NewRouter(cfg config.Config, repo *store.MemoryStore) http.Handler {
	api := &API{
		mode: cfg.ModeOrDefault(),
		repo: repo,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/items", api.handleItems)
	mux.HandleFunc("/api/items/by-id/", api.handleItemsByID)
	mux.HandleFunc("/api/mode", api.handleMode)
	mux.HandleFunc("/", api.handleNotFound)
	return mux
}

func (a *API) handleItems(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, a.repo.List())
	case http.MethodPost:
		req, err := readCreateItemRequest(r)
		if err != nil {
			writeModeAwareError(w, a.mode, http.StatusBadRequest, err.Error())
			return
		}
		created := a.repo.Create(req.Name, req.Price)
		w.Header().Set("Location", "/api/items/by-id/"+created.ID)
		writeJSON(w, http.StatusCreated, created)
	default:
		a.handleNotFound(w, r)
	}
}

func (a *API) handleItemsByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		a.handleNotFound(w, r)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/items/by-id/")
	if id == "" || strings.Contains(id, "/") {
		writeModeAwareError(w, a.mode, http.StatusBadRequest, "Идентификатор задан неверно")
		return
	}

	item, found := a.repo.Get(id)
	if !found {
		writeModeAwareError(w, a.mode, http.StatusNotFound, "Элемент не найден")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (a *API) handleNotFound(w http.ResponseWriter, _ *http.Request) {
	writeModeAwareError(w, a.mode, http.StatusNotFound, "Маршрут не найден")
}

type createItemRequest struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

func readCreateItemRequest(r *http.Request) (createItemRequest, error) {
	defer r.Body.Close()

	var req createItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return createItemRequest{}, errors.New("тело запроса не является корректным JSON")
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return createItemRequest{}, errors.New("поле name не должно быть пустым")
	}
	if req.Price < 0 {
		return createItemRequest{}, errors.New("поле price задано неверно")
	}
	return req, nil
}
