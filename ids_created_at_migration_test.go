package email

import (
	"slices"
	"testing"
)

const idsCreatedAtMigration = "20261215-230639-000"

// Emails and drafts stored before the migration keep their IDs and
// everything else, made when fetched or last saved; the search index still
// finds every email, and forgets one that is deleted.
func TestIDsCreatedAtMigration_KeepsMailAndStampsIt(t *testing.T) {
	db := openCoreSQLite(t)
	migrateBetween(t, db, "", idsCreatedAtMigration)
	for _, q := range []string{
		`INSERT INTO emails (id, account_id, folder_id, message_id, subject, from_name, from_address, date, body_text, uid, fetched_at, thread_id) VALUES ('em-1', 'acc-1', 'fold-1', '<m1@x>', 'Wombat ledger', 'Alice', 'alice@x', 1600000000, 'the wombat sums', 7, 1700000001, 't1')`,
		`INSERT INTO emails (id, account_id, folder_id, message_id, subject, date, body_text, uid, fetched_at) VALUES ('em-2', 'acc-1', 'fold-1', '<m2@x>', 'Otter news', 1600000001, 'otters', 8, 1700000002)`,
		`INSERT INTO drafts (id, account_id, to_addresses, subject, body_text, updated_at) VALUES ('dr-1', 'acc-1', 'bob@x', 'Hi', 'hello', 1700000003)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	data := map[string]string{
		"emails": `SELECT id, account_id, folder_id, message_id, subject, from_name, from_address, to_addresses, date, snippet, body_text, body_html, is_read, is_starred, has_attachments, uid, fetched_at, deleted_at, thread_id, in_reply_to, references_header, is_dangerous, unsubscribe_url, unsubscribe_post FROM emails ORDER BY id`,
		"drafts": `SELECT id, account_id, to_addresses, cc_addresses, bcc_addresses, subject, body_text, body_html, in_reply_to, updated_at FROM drafts ORDER BY id`,
	}
	before := map[string][]string{}
	for table, q := range data {
		before[table] = rowsOf(t, db, q)
	}

	migrateBetween(t, db, idsCreatedAtMigration, "")

	for table, q := range data {
		if after := rowsOf(t, db, q); !slices.Equal(before[table], after) {
			t.Errorf("%s changed: %v, were %v", table, after, before[table])
		}
	}
	requireStamps(t, db, "emails", "id", map[string]int64{"em-1": 1700000001, "em-2": 1700000002})
	requireStamps(t, db, "drafts", "id", map[string]int64{"dr-1": 1700000003})
	requireNewRowStamped(t, db, "emails", "id", "em-3", `INSERT INTO emails (id, account_id, folder_id, message_id, subject, date, body_text, uid, fetched_at) VALUES ('em-3', 'acc-1', 'fold-1', '<m3@x>', 'More wombats', 1600000002, 'wombat', 9, 1)`)
	requireNewRowStamped(t, db, "drafts", "id", "dr-2", `INSERT INTO drafts (id, updated_at) VALUES ('dr-2', 1)`)

	const search = `SELECT e.id FROM emails e JOIN emails_fts ON e.rowid = emails_fts.rowid WHERE emails_fts MATCH ? ORDER BY e.id`
	found := func(word string) []string {
		rows, err := db.Query(search, word)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var ids []string
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				t.Fatal(err)
			}
			ids = append(ids, id)
		}
		return ids
	}
	if got := found("wombat"); !slices.Equal(got, []string{"em-1", "em-3"}) {
		t.Fatalf("search for wombat after the migration: %v", got)
	}
	if got := found("otters"); !slices.Equal(got, []string{"em-2"}) {
		t.Fatalf("search for otters after the migration: %v", got)
	}
	if _, err := db.Exec(`DELETE FROM emails WHERE id = 'em-1'`); err != nil {
		t.Fatal(err)
	}
	if got := found("wombat"); !slices.Equal(got, []string{"em-3"}) {
		t.Fatalf("search for wombat after deleting em-1: %v", got)
	}
}
