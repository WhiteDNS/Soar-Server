package panel

import (
	"crypto/hmac"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
	"time"

	bolt "go.etcd.io/bbolt"
)

// Machine API v1 is a stable contract for external managers such as a sales
// panel. Its JSON types are separate from the admin UI's types on purpose:
// internal fields may change, these may only gain optional fields. A breaking
// change needs a new /api/machine/v2/ prefix beside this one.
const machinePrefix = "/api/machine/v1/"

// Only the SHA-256 digest of the bearer token is stored; the token is shown once.
var apiTokenKey = []byte("api_token_sha256")

type MachineAccount struct {
	ID                    string `json:"id"`
	Name                  string `json:"name"`
	Note                  string `json:"note"`
	Engines               string `json:"engines"`
	Enabled               bool   `json:"enabled"`
	Status                string `json:"status"` // active, disabled, expired or exhausted
	QuotaBytes            int64  `json:"quota_bytes"`
	UploadBytes           int64  `json:"upload_bytes"`
	DownloadBytes         int64  `json:"download_bytes"`
	ExpiresAt             int64  `json:"expires_at"` // Unix milliseconds, 0 = never
	RateBytes             int64  `json:"rate_bytes"`
	StreamLimit           int    `json:"stream_limit"`
	SoarSessionLimit      int    `json:"soar_session_limit"`
	CottenSessionLimit    int    `json:"cotten_session_limit"`
	MasterDNSSessionLimit int    `json:"masterdns_session_limit"`
	Revision              uint64 `json:"revision"`
	UsageEpoch            uint64 `json:"usage_epoch"`
	PublicKey             string `json:"public_key"`
	CreatedAt             int64  `json:"created_at"`
	UpdatedAt             int64  `json:"updated_at"`
	LastSeen              int64  `json:"last_seen"`
}

type MachineAccountInput struct {
	Name                  string `json:"name"`
	Note                  string `json:"note"`
	Engines               string `json:"engines"`
	Enabled               bool   `json:"enabled"`
	QuotaBytes            int64  `json:"quota_bytes"`
	ExpiresAt             int64  `json:"expires_at"`
	RateBytes             int64  `json:"rate_bytes"`
	StreamLimit           int    `json:"stream_limit"`
	SoarSessionLimit      *int   `json:"soar_session_limit,omitempty"`
	CottenSessionLimit    *int   `json:"cotten_session_limit,omitempty"`
	MasterDNSSessionLimit *int   `json:"masterdns_session_limit,omitempty"`
	Revision              uint64 `json:"revision"` // required by PUT; a stale value returns 409
}

func machineAccount(c Client, now time.Time) MachineAccount {
	return MachineAccount{c.ID, c.Name, c.Note, c.Engines, c.Enabled, c.Status(now), c.QuotaBytes, c.UploadBytes, c.DownloadBytes,
		c.ExpiresAt, c.RateBytes, c.StreamLimit, c.SoarSessionLimit, c.CottenSessionLimit, c.MasterDNSSessionLimit,
		c.Revision, c.UsageEpoch, c.PublicKey, c.CreatedAt, c.UpdatedAt, c.LastSeen}
}

func (in MachineAccountInput) client() ClientInput {
	return ClientInput{Engines: in.Engines, Name: in.Name, Note: in.Note, Enabled: in.Enabled, QuotaBytes: in.QuotaBytes,
		ExpiresAt: in.ExpiresAt, RateBytes: in.RateBytes, StreamLimit: in.StreamLimit, SoarSessionLimit: in.SoarSessionLimit,
		CottenSessionLimit: in.CottenSessionLimit, MasterDNSSessionLimit: in.MasterDNSSessionLimit, Revision: in.Revision}
}

func (s *Store) RotateAPIToken() (string, error) {
	raw := make([]byte, 32)
	if _, e := rand.Read(raw); e != nil {
		return "", e
	}
	e := s.db.Update(func(tx *bolt.Tx) error {
		if e := tx.Bucket(meta).Put(apiTokenKey, subscriptionDigest(raw)); e != nil {
			return e
		}
		return addEvent(tx, "api.token_rotated", "")
	})
	if e != nil {
		return "", e
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func (s *Store) RevokeAPIToken() error {
	return s.db.Update(func(tx *bolt.Tx) error {
		if e := tx.Bucket(meta).Delete(apiTokenKey); e != nil {
			return e
		}
		return addEvent(tx, "api.token_revoked", "")
	})
}

func (s *Store) APITokenConfigured() (yes bool) {
	s.db.View(func(tx *bolt.Tx) error { yes = tx.Bucket(meta).Get(apiTokenKey) != nil; return nil })
	return
}

func (s *Store) checkAPIToken(encoded string) (ok bool) {
	raw, e := base64.RawURLEncoding.DecodeString(encoded)
	if e != nil || len(raw) != 32 || len(encoded) != 43 {
		return false
	}
	digest := subscriptionDigest(raw)
	s.db.View(func(tx *bolt.Tx) error {
		want := tx.Bucket(meta).Get(apiTokenKey)
		ok = want != nil && hmac.Equal(want, digest)
		return nil
	})
	return
}

// No cookie is involved, so CSRF does not apply; browsers cannot attach this
// header cross-origin without a CORS preflight the panel never approves.
func (h *HTTP) machineAPI(w http.ResponseWriter, r *http.Request) {
	encoded, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || !h.store.checkAPIToken(encoded) {
		errorReply(w, 401, errors.New("invalid API token"))
		return
	}
	rest, ok := strings.CutPrefix(r.URL.Path, machinePrefix)
	if !ok {
		errorReply(w, 403, errors.New("API token is limited to "+machinePrefix))
		return
	}
	observed := &diagnosticResponseWriter{ResponseWriter: w}
	defer h.logRequest(observed, r)
	h.machineRoute(observed, r, strings.Split(rest, "/"))
}

func (h *HTTP) machineRoute(w http.ResponseWriter, r *http.Request, parts []string) {
	now := time.Now()
	switch {
	case len(parts) == 1 && parts[0] == "info" && r.Method == "GET":
		jsonReply(w, 200, map[string]any{"api": "machine/v1", "panel_version": Version, "max_accounts": MaxClients})
	case len(parts) == 1 && parts[0] == "accounts" && r.Method == "GET":
		list, e := h.store.List()
		if e != nil {
			errorReply(w, 500, errors.New("cannot read accounts"))
			return
		}
		out := make([]MachineAccount, 0, len(list))
		for _, c := range list {
			if !c.InstallerProbe {
				out = append(out, machineAccount(c, now))
			}
		}
		jsonReply(w, 200, map[string]any{"accounts": out})
	case len(parts) == 1 && parts[0] == "accounts" && r.Method == "POST":
		var in MachineAccountInput
		if e := decodeJSON(w, r, &in); e != nil {
			errorReply(w, 400, e)
			return
		}
		c, e := h.applyAccountAction("create", "", in.client(), nil)
		if machineError(w, e) {
			return
		}
		jsonReply(w, 201, machineAccount(c, now))
	case len(parts) >= 2 && parts[0] == "accounts" && len(parts[1]) == 32 && len(parts) <= 3:
		h.machineAccountRoute(w, r, parts[1], strings.Join(parts[2:], ""), now)
	default:
		errorReply(w, 404, errors.New("unknown machine API route"))
	}
}

func (h *HTTP) machineAccountRoute(w http.ResponseWriter, r *http.Request, id, action string, now time.Time) {
	c, e := h.store.Get(id)
	if e != nil || c.InstallerProbe {
		errorReply(w, 404, ErrNotFound)
		return
	}
	switch {
	case action == "" && r.Method == "GET":
		jsonReply(w, 200, machineAccount(c, now))
	case action == "" && r.Method == "PUT":
		var in MachineAccountInput
		if e := decodeJSON(w, r, &in); e != nil {
			errorReply(w, 400, e)
			return
		}
		c, e = h.applyAccountAction("edit", id, in.client(), nil)
		if machineError(w, e) {
			return
		}
		jsonReply(w, 200, machineAccount(c, now))
	case action == "" && r.Method == "DELETE":
		_, e = h.applyAccountAction("delete", id, ClientInput{}, nil)
		if !machineError(w, e) {
			jsonReply(w, 200, map[string]bool{"ok": true})
		}
	case (action == "reset" || action == "rotate" || action == "disconnect") && r.Method == "POST":
		_, e = h.applyAccountAction(action, id, ClientInput{}, nil)
		if machineError(w, e) {
			return
		}
		c, _ = h.store.Get(id)
		jsonReply(w, 200, machineAccount(c, now))
	case action == "profiles" && r.Method == "GET":
		domains, e := h.store.ProfilesByDomain(id)
		if e != nil {
			errorReply(w, 500, errors.New("cannot render profiles"))
			return
		}
		profiles := []string{}
		for _, d := range domains { // preferred tunnel domain first, as in subscriptions
			for _, engine := range profileEngines {
				if link := d.Links[engine]; link != "" {
					profiles = append(profiles, link)
				}
			}
		}
		jsonReply(w, 200, map[string]any{"profiles": profiles})
	default:
		errorReply(w, 405, errors.New("unsupported method for this route"))
	}
}

func machineError(w http.ResponseWriter, e error) bool {
	switch {
	case e == nil:
		return false
	case errors.Is(e, ErrNotFound):
		errorReply(w, 404, e)
	case errors.Is(e, ErrConflict):
		errorReply(w, 409, e)
	case errors.Is(e, errAccountRuntimeSync):
		errorReply(w, 500, e)
	default:
		errorReply(w, 400, e)
	}
	return true
}

// Session-only management of the token, so it can rotate without a restart.
func (h *HTTP) apiTokenAdmin(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		jsonReply(w, 200, map[string]bool{"configured": h.store.APITokenConfigured()})
	case "POST":
		t, e := h.store.RotateAPIToken()
		if e != nil {
			errorReply(w, 500, errors.New("cannot create API token"))
			return
		}
		jsonReply(w, 200, map[string]string{"token": t})
	case "DELETE":
		if e := h.store.RevokeAPIToken(); e != nil {
			errorReply(w, 500, errors.New("cannot revoke API token"))
			return
		}
		jsonReply(w, 200, map[string]bool{"ok": true})
	default:
		w.WriteHeader(405)
	}
}
