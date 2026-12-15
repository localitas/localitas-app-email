package email

import (
	"net/http"

	client "github.com/localitas/localitas-go"
)

// roleSpec is what the app asks the cluster's admin for, its roles.json:
// its scheduled sync acts for each account's owner, saving their
// attachments and having them scanned as that person.
var roleSpec = client.RoleSpec{Roles: []client.RoleRequest{{
	Name:         "sync",
	Description:  "The scheduled sync acts for each mail account's owner",
	Level:        client.ScopeWrite,
	ActsForUsers: true,
	Jobs:         []string{"sync-mailboxes"},
}}}

func HandleRoles(w http.ResponseWriter, r *http.Request) {
	roleSpec.ServeHTTP(w, r)
}
