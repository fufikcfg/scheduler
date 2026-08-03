package http

import (
	"encoding/json"
	"net/http"
)

func (h *TasksHandler) Health(rw http.ResponseWriter, r *http.Request) {
	_ = json.NewEncoder(rw).Encode("healthy")
}
