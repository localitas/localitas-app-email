package email

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	client "github.com/localitas/localitas-go"
)

// ownersCore stands in for core where the mail app acts for the people
// whose mail it keeps: it mints a person's token on the app's or its job's
// request, and serves a stored attachment's bytes, noting who asked each.
type ownersCore struct {
	*httptest.Server
	mu    sync.Mutex
	asked []string
}

// callerOf is who a request to core comes from: the person an identity
// token names, "app" for the app's own token, "job" for a job's.
func callerOf(r *http.Request) string {
	token := client.TokenFromRequest(r)
	if token == testAPIToken {
		return "app"
	}
	claims, err := client.ParseBearerToken(token)
	switch {
	case err != nil:
		return "nobody"
	case claims.Try != "":
		return "job"
	default:
		return claims.UserID
	}
}

func newOwnersCore(t *testing.T) *ownersCore {
	t.Helper()
	c := &ownersCore{}
	note := func(what string) {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.asked = append(c.asked, what)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/auth/identity/for-user", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			UserID     string `json:"user_id"`
			Permission string `json:"permission"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		note("for-user " + req.UserID + " by " + callerOf(r))
		json.NewEncoder(w).Encode(struct {
			Token string `json:"token"`
		}{signer.Token(client.TokenInfo{UserID: req.UserID, Email: req.UserID + "@example.com", Permission: req.Permission})})
	})
	mux.HandleFunc("GET /apps/filesystem/managed/{id...}", func(w http.ResponseWriter, r *http.Request) {
		note("file by " + callerOf(r))
		w.Write([]byte("%PDF"))
	})
	c.Server = httptest.NewServer(mux)
	t.Cleanup(c.Close)
	return c
}

func (c *ownersCore) askedOf() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := slices.Clone(c.asked)
	slices.Sort(out)
	return out
}

// newOwnersEnv is newTestEnv with the app talking to core.
func newOwnersEnv(t *testing.T, core *ownersCore) *testEnv {
	t.Helper()
	env := newTestEnv(t)
	app := New(client.New(core.URL).WithToken(testAPIToken), "/")
	app.Store = env.store
	app.CoreURL, app.AuthToken = core.URL, testAPIToken
	env.mux = http.NewServeMux()
	app.RegisterRoutes(env.mux)
	return env
}

// Core's scheduled sync acts for each account's owner: it asks core for the
// owner's token with its job's token, so what the mail it saves is the
// owner's, and the job's role decides it may.
func TestSyncAll_ActsForEachAccountsOwnerWithTheJobsToken(t *testing.T) {
	core := newOwnersCore(t)
	env := newOwnersEnv(t, core)
	job := signer.Token(client.TokenInfo{System: true, Permission: "admin", Job: "sync-all", Run: "r1", Try: "r1/sync/1"})
	req := httptest.NewRequest("POST", "/api/sync-all", nil)
	req.Header.Set("Authorization", "Bearer "+job)
	w := httptest.NewRecorder()
	env.mux.ServeHTTP(w, req)
	expectStatus(t, w, http.StatusOK, "core's scheduled sync")
	if got, want := core.askedOf(), []string{"for-user alice by job", "for-user bob by job"}; !slices.Equal(got, want) {
		t.Fatalf("the scheduled sync asked core %v, want each owner's token by its job's: %v", got, want)
	}
}

// A person downloading an attachment reads its bytes as themselves: the
// file is theirs, and core reads it for them, not for the app.
func TestDownloadAttachment_ReadsTheFileAsThePersonAsking(t *testing.T) {
	core := newOwnersCore(t)
	env := newOwnersEnv(t, core)
	w := env.as("alice", "GET", "/api/attachments/"+env.alice.attachment.ID+"/download", nil)
	expectStatus(t, w, http.StatusOK, "alice downloads her attachment")
	if got := core.askedOf(); !slices.Equal(got, []string{"file by alice"}) || !strings.HasPrefix(w.Body.String(), "%PDF") {
		t.Fatalf("alice's download asked core %v and got %q, want the file read as alice", got, w.Body.String())
	}
}
