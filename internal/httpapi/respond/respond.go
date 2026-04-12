package respond

import (
	"encoding/json"
	"net/http"
)

func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(v); err != nil {
		Error(w, http.StatusInternalServerError, err)
	}
}

func Error(w http.ResponseWriter, status int, err error) {
	http.Error(w, err.Error(), status)
}
