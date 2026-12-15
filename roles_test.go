package email

import (
	"encoding/json"
	"net/http/httptest"
	"path"
	"testing"

	client "github.com/localitas/localitas-go"
)

// The role the app asks for is taken by the jobs that need it: each job it
// names is one its cron.json declares.
func TestRolesJSON_AsksForTheRoleItsSyncNeeds(t *testing.T) {
	w := httptest.NewRecorder()
	HandleRoles(w, httptest.NewRequest("GET", "/roles.json", nil))
	var spec client.RoleSpec
	if err := json.NewDecoder(w.Body).Decode(&spec); err != nil || len(spec.Roles) == 0 {
		t.Fatalf("roles.json: %v, %+v", err, spec)
	}
	for _, role := range spec.Roles {
		for _, job := range role.Jobs {
			found := false
			for _, declared := range cronSpec.Jobs {
				if ok, _ := path.Match(job, declared.Name); ok {
					found = true
				}
			}
			if !found {
				t.Errorf("role %s names job %q, which cron.json does not declare", role.Name, job)
			}
		}
	}
}
