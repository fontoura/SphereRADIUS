package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/fontoura/spheradius/internal/config"
	"github.com/fontoura/spheradius/internal/control"
)

// Handler serves the radlet management endpoints under the fixed API base
// path. It reads effective config from cfg and tracks radlets in registry.
type Handler struct {
	cfg      *config.Config
	registry *control.Registry
	logger   *slog.Logger
}

// NewHandler creates a radlet API handler. If logger is nil a default logger
// is used.
func NewHandler(cfg *config.Config, registry *control.Registry, logger *slog.Logger) *Handler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{cfg: cfg, registry: registry, logger: logger}
}

// Register wires the radlet endpoints onto the given mux under the fixed
// /api/v1 base path.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc(config.APIBasePath+"/radlets/register", h.handleRegister)
	mux.HandleFunc(config.APIBasePath+"/radlets/", h.handleRadletByID)
}

func (h *Handler) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req RegisterRequest
	if !h.decode(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.RadletID) == "" {
		h.writeError(w, http.StatusBadRequest, "radletId is required")
		return
	}

	h.registry.Register(control.Registration{
		RadletID:  req.RadletID,
		Version:   req.Version,
		Host:      req.Host,
		StartTime: req.StartTime,
	})
	h.logger.Info("radlet registered", "radletId", req.RadletID, "version", req.Version)

	h.writeJSON(w, http.StatusOK, RegisterResponse{
		RadletID: req.RadletID,
		Config:   radletConfigFromConfig(h.cfg),
	})
}

func (h *Handler) handleRadletByID(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, config.APIBasePath+"/radlets/")
	parts := strings.Split(rest, "/")
	if len(parts) != 2 || parts[0] == "" {
		h.writeError(w, http.StatusNotFound, "not found")
		return
	}

	id, action := parts[0], parts[1]
	switch action {
	case "config":
		h.handleConfig(w, r, id)
	case "status":
		h.handleStatus(w, r, id)
	default:
		h.writeError(w, http.StatusNotFound, "not found")
	}
}

func (h *Handler) handleConfig(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != http.MethodGet {
		h.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if _, ok := h.registry.Get(id); !ok {
		h.writeError(w, http.StatusNotFound, "radlet not registered")
		return
	}
	h.writeJSON(w, http.StatusOK, ConfigResponse{
		RadletID: id,
		Config:   radletConfigFromConfig(h.cfg),
	})
}

func (h *Handler) handleStatus(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != http.MethodPost {
		h.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req StatusRequest
	if !h.decode(w, r, &req) {
		return
	}
	ok := h.registry.UpdateStatus(id, control.StatusUpdate{
		Healthy:       req.Healthy,
		UptimeSeconds: req.UptimeSeconds,
		RequestsTotal: req.RequestsTotal,
		AcceptsTotal:  req.AcceptsTotal,
		RejectsTotal:  req.RejectsTotal,
		LastError:     req.LastError,
	})
	if !ok {
		h.writeError(w, http.StatusNotFound, "radlet not registered")
		return
	}
	h.writeJSON(w, http.StatusOK, StatusResponse{Accepted: true})
}

func (h *Handler) decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return false
	}
	return true
}

func (h *Handler) writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		h.logger.Error("encode response failed", "error", err)
	}
}

func (h *Handler) writeError(w http.ResponseWriter, status int, message string) {
	h.writeJSON(w, status, ErrorResponse{Error: message})
}
