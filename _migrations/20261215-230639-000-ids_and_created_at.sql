-- Every record has its own internal ID and the moment it was made. Emails
-- and drafts keep their IDs; an email was made when it was fetched, a draft
-- when it was last saved. SQLite cannot add a column with a non-constant
-- default, so each table is rebuilt
-- (https://sqlite.org/lang_altertable.html#otheralter) with its indexes and
-- triggers. The rebuilt emails take new rowids, so their search index is
-- rebuilt from them.

CREATE TABLE IF NOT EXISTS emails_new (
    id TEXT PRIMARY KEY,
    account_id TEXT NOT NULL,
    folder_id TEXT NOT NULL,
    message_id TEXT NOT NULL,
    subject TEXT NOT NULL DEFAULT '',
    from_name TEXT NOT NULL DEFAULT '',
    from_address TEXT NOT NULL DEFAULT '',
    to_addresses TEXT NOT NULL DEFAULT '',
    date INTEGER NOT NULL,
    snippet TEXT NOT NULL DEFAULT '',
    body_text TEXT NOT NULL DEFAULT '',
    body_html TEXT NOT NULL DEFAULT '',
    is_read INTEGER NOT NULL DEFAULT 0,
    is_starred INTEGER NOT NULL DEFAULT 0,
    has_attachments INTEGER NOT NULL DEFAULT 0,
    uid INTEGER NOT NULL DEFAULT 0,
    fetched_at INTEGER NOT NULL,
    deleted_at INTEGER,
    thread_id TEXT DEFAULT '',
    in_reply_to TEXT DEFAULT '',
    references_header TEXT DEFAULT '',
    is_dangerous INTEGER NOT NULL DEFAULT 0,
    unsubscribe_url TEXT NOT NULL DEFAULT '',
    unsubscribe_post INTEGER NOT NULL DEFAULT 0,
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    FOREIGN KEY (account_id) REFERENCES accounts(id) ON DELETE CASCADE,
    FOREIGN KEY (folder_id) REFERENCES folders(id) ON DELETE CASCADE,
    UNIQUE(account_id, folder_id, uid)
);

INSERT INTO emails_new (id, account_id, folder_id, message_id, subject, from_name, from_address, to_addresses, date, snippet, body_text, body_html, is_read, is_starred, has_attachments, uid, fetched_at, deleted_at, thread_id, in_reply_to, references_header, is_dangerous, unsubscribe_url, unsubscribe_post, created_at)
SELECT id, account_id, folder_id, message_id, subject, from_name, from_address, to_addresses, date, snippet, body_text, body_html, is_read, is_starred, has_attachments, uid, fetched_at, deleted_at, thread_id, in_reply_to, references_header, is_dangerous, unsubscribe_url, unsubscribe_post, fetched_at
FROM emails;

DROP TABLE emails;

ALTER TABLE emails_new RENAME TO emails;

CREATE INDEX IF NOT EXISTS idx_emails_account ON emails(account_id);
CREATE INDEX IF NOT EXISTS idx_emails_folder ON emails(folder_id);
CREATE INDEX IF NOT EXISTS idx_emails_date ON emails(date DESC);
CREATE INDEX IF NOT EXISTS idx_emails_is_read ON emails(is_read);

CREATE TRIGGER IF NOT EXISTS emails_ai AFTER INSERT ON emails BEGIN
    INSERT INTO emails_fts(rowid, subject, from_name, from_address, body_text)
    VALUES (new.rowid, new.subject, new.from_name, new.from_address, new.body_text);
END;

CREATE TRIGGER IF NOT EXISTS emails_ad AFTER DELETE ON emails BEGIN
    INSERT INTO emails_fts(emails_fts, rowid, subject, from_name, from_address, body_text)
    VALUES ('delete', old.rowid, old.subject, old.from_name, old.from_address, old.body_text);
END;

CREATE TRIGGER IF NOT EXISTS emails_au AFTER UPDATE ON emails BEGIN
    INSERT INTO emails_fts(emails_fts, rowid, subject, from_name, from_address, body_text)
    VALUES ('delete', old.rowid, old.subject, old.from_name, old.from_address, old.body_text);
    INSERT INTO emails_fts(rowid, subject, from_name, from_address, body_text)
    VALUES (new.rowid, new.subject, new.from_name, new.from_address, new.body_text);
END;

INSERT INTO emails_fts(emails_fts) VALUES ('rebuild');

CREATE TABLE IF NOT EXISTS drafts_new (
    id TEXT PRIMARY KEY,
    account_id TEXT NOT NULL DEFAULT '',
    to_addresses TEXT NOT NULL DEFAULT '',
    cc_addresses TEXT NOT NULL DEFAULT '',
    bcc_addresses TEXT NOT NULL DEFAULT '',
    subject TEXT NOT NULL DEFAULT '',
    body_text TEXT NOT NULL DEFAULT '',
    body_html TEXT NOT NULL DEFAULT '',
    in_reply_to TEXT NOT NULL DEFAULT '',
    updated_at INTEGER NOT NULL,
    created_at INTEGER NOT NULL DEFAULT (unixepoch())
);

INSERT INTO drafts_new (id, account_id, to_addresses, cc_addresses, bcc_addresses, subject, body_text, body_html, in_reply_to, updated_at, created_at)
SELECT id, account_id, to_addresses, cc_addresses, bcc_addresses, subject, body_text, body_html, in_reply_to, updated_at, updated_at
FROM drafts;

DROP TABLE drafts;

ALTER TABLE drafts_new RENAME TO drafts;
