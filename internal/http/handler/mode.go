package handler

import "net/http"

func (a *API) handleMode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeModeAwareError(w, a.mode, http.StatusNotFound, "Маршрут не найден")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"mode": a.mode,
	})
}
