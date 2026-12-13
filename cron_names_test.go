package email

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	client "github.com/localitas/localitas-go"
)

// Every job the app serves in its cron.json is named and tagged as core
// takes it, so the cluster's roles can take it by name or tag.
func TestCronJSON_EveryJobIsNamedForRoles(t *testing.T) {
	w := httptest.NewRecorder()
	HandleCron(w, httptest.NewRequest("GET", "/cron.json", nil))
	var spec client.CronSpec
	if err := json.NewDecoder(w.Body).Decode(&spec); err != nil {
		t.Fatal(err)
	}
	if len(spec.Jobs) == 0 {
		t.Fatal("cron.json lists no jobs")
	}
	if err := spec.Check(); err != nil {
		t.Fatal(err)
	}
}
