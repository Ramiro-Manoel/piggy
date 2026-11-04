package handler

import "net/http"

func (h *Handler) sync(w http.ResponseWriter, r *http.Request) {
	if err := h.refreshSvc.Sync(h.institutionID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
