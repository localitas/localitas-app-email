package email

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/oklog/ulid/v2"
)

const idsPerKind = 50

// assertULIDsInCreationOrder fails unless every id is a ULID and the ids,
// listed in the order they were made, are strictly increasing: distinct, and
// sorting them gives creation order.
func assertULIDsInCreationOrder(t *testing.T, kind string, ids []string) {
	t.Helper()
	if len(ids) == 0 {
		t.Fatalf("no %s ids", kind)
	}
	for i, id := range ids {
		if _, err := ulid.ParseStrict(id); err != nil {
			t.Fatalf("%s id %q is not a ULID: %v", kind, id, err)
		}
		if i > 0 && ids[i-1] >= id {
			t.Fatalf("%s ids out of creation order or repeated: %q then %q", kind, ids[i-1], id)
		}
	}
}

// Accounts, folders, emails, attachments, filters and drafts made back to
// back get distinct ULIDs that sort in the order they were made.
func TestStore_RecordIDsAreULIDsInCreationOrder(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	s := env.store
	mb := env.alice
	port := closedPort(t)

	var accountIDs, folderIDs, emailIDs, attachmentIDs, filterIDs, draftIDs []string
	for i := range idsPerKind {
		acct, err := s.CreateAccount(ctx, "alice", "alice", fmt.Sprintf("alice%d@example.com", i), "imap", "127.0.0.1", port, "127.0.0.1", port, "alice", "pw", "", "", false, "")
		if err != nil {
			t.Fatal(err)
		}
		accountIDs = append(accountIDs, acct.ID)
	}
	for i := range idsPerKind {
		f, err := s.UpsertFolder(ctx, mb.account.ID, fmt.Sprintf("Folder %d", i), fmt.Sprintf("folder-%d", i))
		if err != nil {
			t.Fatal(err)
		}
		folderIDs = append(folderIDs, f.ID)
	}
	for i := range idsPerKind {
		e := env.addEmail(mb, uint32(100+i), fmt.Sprintf("note %d", i), "")
		emailIDs = append(emailIDs, e.ID)
	}
	for i := range idsPerKind {
		a, err := s.InsertAttachment(ctx, mb.email.ID, mb.account.ID, fmt.Sprintf("a%d.pdf", i), "application/pdf", fmt.Sprintf("file-%d", i), 10)
		if err != nil {
			t.Fatal(err)
		}
		attachmentIDs = append(attachmentIDs, a.ID)
	}
	for range idsPerKind {
		f, err := s.CreateFilter(ctx, "alice", mb.account.ID, "from:newsletter => star")
		if err != nil {
			t.Fatal(err)
		}
		filterIDs = append(filterIDs, f.ID)
	}
	for i := range idsPerKind {
		d, err := s.SaveDraft(ctx, "alice", "", mb.account.ID, "friend@example.com", "", "", fmt.Sprintf("draft %d", i), "body", "", "")
		if err != nil {
			t.Fatal(err)
		}
		draftIDs = append(draftIDs, d.ID)
	}

	assertULIDsInCreationOrder(t, "account", accountIDs)
	assertULIDsInCreationOrder(t, "folder", folderIDs)
	assertULIDsInCreationOrder(t, "email", emailIDs)
	assertULIDsInCreationOrder(t, "attachment", attachmentIDs)
	assertULIDsInCreationOrder(t, "filter", filterIDs)
	assertULIDsInCreationOrder(t, "draft", draftIDs)
}

// Re-upserting a folder keeps the ULID it was first stored under.
func TestUpsertFolder_KeepsItsFirstULID(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	first, err := env.store.UpsertFolder(ctx, env.alice.account.ID, "Archive", "Archive")
	if err != nil {
		t.Fatal(err)
	}
	again, err := env.store.UpsertFolder(ctx, env.alice.account.ID, "Archive (renamed)", "Archive")
	if err != nil {
		t.Fatal(err)
	}
	if again.ID != first.ID {
		t.Fatalf("folder id changed on upsert: %s then %s", first.ID, again.ID)
	}
	assertULIDsInCreationOrder(t, "folder", []string{first.ID})
}

// Message-IDs made in a tight loop are all <ULID.account@localitas>, never
// repeat, and sort in the order they were made.
func TestNewMessageID_ManyAreUniqueULIDsForTheAccount(t *testing.T) {
	const n = 10000
	const account = "alice.smith@example.com"
	seen := make(map[string]bool, n)
	ulids := make([]string, 0, n)
	for range n {
		msgID := newMessageID(account)
		if seen[msgID] {
			t.Fatalf("Message-ID %q made twice", msgID)
		}
		seen[msgID] = true
		inner, ok := strings.CutPrefix(msgID, "<")
		if !ok {
			t.Fatalf("Message-ID %q does not start with <", msgID)
		}
		if inner, ok = strings.CutSuffix(inner, "@localitas>"); !ok {
			t.Fatalf("Message-ID %q does not end with @localitas>", msgID)
		}
		id, rest, ok := strings.Cut(inner, ".")
		if !ok || rest != account {
			t.Fatalf("Message-ID %q is not <ULID.%s@localitas>", msgID, account)
		}
		ulids = append(ulids, id)
	}
	assertULIDsInCreationOrder(t, "Message-ID", ulids)
}
