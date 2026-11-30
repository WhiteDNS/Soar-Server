package panel

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func machineRequest(t *testing.T, base, token, method, path string, body any, status int) []byte {
	t.Helper()
	var raw []byte
	if body != nil {
		raw, _ = json.Marshal(body)
	}
	r, _ := http.NewRequest(method, base+path, bytes.NewReader(raw))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	response, e := http.DefaultClient.Do(r)
	if e != nil {
		t.Fatal(e)
	}
	defer response.Body.Close()
	value, _ := io.ReadAll(response.Body)
	if response.StatusCode != status {
		t.Fatalf("%s %s: want %d got %d: %s", method, path, status, response.StatusCode, value)
	}
	return value
}

func jsonKeys(t *testing.T, raw []byte) []string {
	t.Helper()
	var m map[string]any
	if e := json.Unmarshal(raw, &m); e != nil {
		t.Fatal(e)
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// The sales panel depends on these names. Adding optional fields is allowed;
// renaming or removing one is a breaking change that needs /api/machine/v2/.
var machineAccountContract = []string{"cotten_session_limit", "created_at", "download_bytes", "enabled", "engines", "expires_at", "id",
	"last_seen", "masterdns_session_limit", "name", "note", "public_key", "quota_bytes", "rate_bytes", "revision", "soar_session_limit",
	"status", "stream_limit", "updated_at", "upload_bytes", "usage_epoch"}

func TestMachineAPIContractV1(t *testing.T) {
	b, s, _ := testBrowser(t)
	const v1 = "/api/machine/v1"
	fake := strings.Repeat("A", 43)
	machineRequest(t, b.url, "", "GET", v1+"/accounts", nil, 401)
	machineRequest(t, b.url, fake, "GET", v1+"/accounts", nil, 401) // no token configured yet

	b.request("/api/api-token", "POST", nil, 401)
	b.login()
	var issued struct{ Token string }
	json.Unmarshal(b.request("/api/api-token", "POST", nil, 200), &issued)
	tok := issued.Token
	if len(tok) != 43 || !s.APITokenConfigured() {
		t.Fatal("token not issued")
	}
	machineRequest(t, b.url, fake, "GET", v1+"/accounts", nil, 401)
	machineRequest(t, b.url, tok[:42], "GET", v1+"/accounts", nil, 401)

	info := machineRequest(t, b.url, tok, "GET", v1+"/info", nil, 200)
	if !reflect.DeepEqual(jsonKeys(t, info), []string{"api", "max_accounts", "panel_version"}) {
		t.Fatalf("info contract: %s", info)
	}

	raw := machineRequest(t, b.url, tok, "POST", v1+"/accounts", MachineAccountInput{Name: "order-1", Note: "order-1", Enabled: true, QuotaBytes: 1 << 30, StreamLimit: 16}, 201)
	if keys := jsonKeys(t, raw); !reflect.DeepEqual(keys, machineAccountContract) {
		t.Fatalf("account contract changed:\n got %v\nwant %v", keys, machineAccountContract)
	}
	var a MachineAccount
	json.Unmarshal(raw, &a)
	if a.Status != "active" || a.Revision == 0 {
		t.Fatalf("created account: %+v", a)
	}
	path := v1 + "/accounts/" + a.ID
	var list struct{ Accounts []MachineAccount }
	json.Unmarshal(machineRequest(t, b.url, tok, "GET", v1+"/accounts", nil, 200), &list)
	if len(list.Accounts) != 1 || list.Accounts[0].ID != a.ID {
		t.Fatal("list mismatch")
	}
	var p struct{ Profiles []string }
	json.Unmarshal(machineRequest(t, b.url, tok, "GET", path+"/profiles", nil, 200), &p)
	if len(p.Profiles) == 0 || !strings.Contains(p.Profiles[0], "://") {
		t.Fatalf("profiles: %+v", p)
	}

	in := MachineAccountInput{Name: a.Name, Note: a.Note, Engines: a.Engines, Enabled: false, QuotaBytes: 2 << 30, StreamLimit: a.StreamLimit, Revision: a.Revision}
	var edited MachineAccount
	json.Unmarshal(machineRequest(t, b.url, tok, "PUT", path, in, 200), &edited)
	if edited.QuotaBytes != 2<<30 || edited.Status != "disabled" {
		t.Fatalf("edit: %+v", edited)
	}
	machineRequest(t, b.url, tok, "PUT", path, in, 409) // stale revision
	var reset MachineAccount
	json.Unmarshal(machineRequest(t, b.url, tok, "POST", path+"/reset", nil, 200), &reset)
	if reset.UsageEpoch != a.UsageEpoch+1 {
		t.Fatal("reset did not start a new usage epoch")
	}
	var rotated MachineAccount
	json.Unmarshal(machineRequest(t, b.url, tok, "POST", path+"/rotate", nil, 200), &rotated)
	if rotated.PublicKey == a.PublicKey {
		t.Fatal("rotate kept the key")
	}
	machineRequest(t, b.url, tok, "POST", path+"/disconnect", nil, 200)
	machineRequest(t, b.url, tok, "GET", v1+"/accounts/"+strings.Repeat("0", 32), nil, 404)
	machineRequest(t, b.url, tok, "POST", v1+"/accounts", map[string]any{"name": "x", "unknown": 1}, 400)

	// The token never reaches the admin UI's API.
	for _, p := range [][2]string{{"GET", "/api/clients"}, {"GET", "/api/backup"}, {"GET", "/api/settings"}, {"GET", "/api/admin"}, {"POST", "/api/api-token"}, {"GET", "/api/events"}} {
		machineRequest(t, b.url, tok, p[0], p[1], nil, 403)
	}

	machineRequest(t, b.url, tok, "DELETE", path, nil, 200)
	machineRequest(t, b.url, tok, "GET", path, nil, 404)
	b.request("/api/api-token", "DELETE", nil, 200)
	machineRequest(t, b.url, tok, "GET", v1+"/accounts", nil, 401)

	// Rotation invalidates the previous token.
	json.Unmarshal(b.request("/api/api-token", "POST", nil, 200), &issued)
	first := issued.Token
	json.Unmarshal(b.request("/api/api-token", "POST", nil, 200), &issued)
	machineRequest(t, b.url, first, "GET", v1+"/accounts", nil, 401)
	machineRequest(t, b.url, issued.Token, "GET", v1+"/accounts", nil, 200)
}
