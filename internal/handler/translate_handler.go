package handler

import (
	"encoding/json"
	"net/http"
	"unicode/utf8"
	"log/slog"

	"rndmBackend/internal/service"
	"rndmBackend/internal/domain"
)

const maxSymbolForTranslate = 250

type TranslateHandler struct {
	service *service.TranslateService
}

func NewTranslateHandler(service *service.TranslateService) *TranslateHandler {
	return &TranslateHandler{service}
}

func (h *TranslateHandler) Translate(w http.ResponseWriter, r *http.Request) {
	var requestData domain.TRrequest

	err := json.NewDecoder(r.Body).Decode(&requestData)
	if err != nil {
		http.Error(w, "Json decode error", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	text := []string{}
	countSymblos := 0
	for _, val := range requestData.Items {
		text = append(text, val.Text)
		countSymblos += utf8.RuneCountInString(val.Text)
	}

	if countSymblos > maxSymbolForTranslate {
		http.Error(w, "Too many symbols", http.StatusBadRequest)
		return
	}

	if countSymblos <= 0 {
		http.Error(w, "Nothing to do", http.StatusBadRequest)
		return
	}

	if len(requestData.Items) == 0 {
		http.Error(w, "Nothing to do", http.StatusBadRequest)
		return
	}

	slog.Debug("Go to service", "count sybmlos", countSymblos)
	translateResp, err := h.service.GetTranslate(text, "ru")
	if err != nil {
		http.Error(w, "Translaste error", http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	err = json.NewEncoder(w).Encode(translateResp)
	if err != nil {
		slog.Error("Json Encode error", "err", err)
		http.Error(w, "Json Encode error", http.StatusInternalServerError)
		return
	}
}