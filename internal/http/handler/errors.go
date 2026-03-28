package handler

import (
	"encoding/json"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeModeAwareError(w http.ResponseWriter, mode string, status int, detailedMessage string) {
	publicMessage := "Ошибка обработки запроса"
	if status == http.StatusNotFound {
		publicMessage = "Маршрут не найден"
	}
	if status == http.StatusTooManyRequests {
		publicMessage = "Слишком много запросов"
	}
	if mode == "учебный" {
		writeText(w, status, detailedMessage)
		return
	}
	writeText(w, status, publicMessage)
}

func writeText(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(message))
}
