package email

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	client "github.com/localitas/localitas-go"
)

// Core refusing the app's database is final: install stops at once and
// says why, instead of asking again forever before the app serves.
func TestInstall_StopsWhenCoreRefusesTheDatabase(t *testing.T) {
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"no role opens it"}`, http.StatusForbidden)
	}))
	defer core.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := New(client.New(core.URL).WithToken("lt_app"), "/").Install(ctx)
	if err == nil || !strings.Contains(err.Error(), "refused") || ctx.Err() != nil {
		t.Fatalf("install over core's refusal = %v (context %v), want it to stop saying core refused", err, ctx.Err())
	}
}
