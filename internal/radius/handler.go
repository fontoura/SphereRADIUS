package radius

import (
	"context"
	"errors"
	"log/slog"

	radiuslib "layeh.com/radius"
	"layeh.com/radius/rfc2865"

	"github.com/fontoura/spheradius/internal/auth"
)

// authHandler processes Access-Request packets for a single deployment. It
// authenticates against the deployment's ordered authenticator list and
// replies with Access-Accept or Access-Reject.
type authHandler struct {
	deployment     string
	authenticators []auth.Authenticator
	counters       *Counters
	logger         *slog.Logger
}

// ServeRADIUS implements radiuslib.Handler. The library has already validated
// the shared secret and request authenticity before this is called.
func (h *authHandler) ServeRADIUS(w radiuslib.ResponseWriter, r *radiuslib.Request) {
	h.counters.IncRequests()

	if r.Code != radiuslib.CodeAccessRequest {
		h.logger.Warn("ignoring non Access-Request packet", "deployment", h.deployment, "code", r.Code.String())
		return
	}

	username := rfc2865.UserName_GetString(r.Packet)
	password := rfc2865.UserPassword_GetString(r.Packet)

	if h.authenticate(r.Context(), username, password) {
		h.counters.IncAccepts()
		h.logger.Info("access accept", "deployment", h.deployment, "username", username)
		h.reply(w, r, radiuslib.CodeAccessAccept)
		return
	}

	h.counters.IncRejects()
	h.logger.Info("access reject", "deployment", h.deployment, "username", username)
	h.reply(w, r, radiuslib.CodeAccessReject)
}

func (h *authHandler) authenticate(ctx context.Context, username, password string) bool {
	if username == "" {
		return false
	}
	for _, authenticator := range h.authenticators {
		err := authenticator.Authenticate(ctx, username, password)
		if err == nil {
			return true
		}
		if errors.Is(err, auth.ErrInvalidCredentials) {
			continue
		}
		h.logger.Error("auth source error",
			"deployment", h.deployment,
			"authSource", authenticator.Name(),
			"username", username,
			"error", err,
		)
	}
	return false
}

func (h *authHandler) reply(w radiuslib.ResponseWriter, r *radiuslib.Request, code radiuslib.Code) {
	if err := w.Write(r.Response(code)); err != nil {
		h.logger.Error("failed to write RADIUS response", "deployment", h.deployment, "error", err)
	}
}
