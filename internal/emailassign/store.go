package emailassign

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	"github.com/jmoiron/sqlx"
)

// Evaluate loads the team, the inbox addresses and the waiting contact, then decides.
// messages are oldest first and already include the message being ingested.
func Evaluate(db *sqlx.DB, inboxID int, messages []Header) (Decision, error) {
	waitingID, err := ensureWaiting(db)
	if err != nil {
		return Decision{}, err
	}
	team, err := teamEmails(db)
	if err != nil {
		return Decision{}, err
	}
	inbox, err := inboxEmails(db, inboxID)
	if err != nil {
		return Decision{}, err
	}
	return Decide(messages, lookup(db), team, inbox, waitingID), nil
}

// BlocksDomainMatch reports whether email belongs to an agent or to this inbox.
// Those addresses do not receive an organization from their domain.
func BlocksDomainMatch(db *sqlx.DB, inboxID int, email string) (bool, error) {
	email = canon(email)
	if email == "" {
		return false, nil
	}
	team, err := teamEmails(db)
	if err != nil {
		return false, err
	}
	if _, ok := team[email]; ok {
		return true, nil
	}
	inbox, err := inboxEmails(db, inboxID)
	if err != nil {
		return false, err
	}
	_, ok := inbox[email]
	return ok, nil
}

// Provisional reports whether an email conversation may still be reassigned.
// A locked conversation, a non-email conversation, and one already on a customer stay put.
func Provisional(db *sqlx.DB, conversationID int) (bool, error) {
	var row struct {
		Channel    string         `db:"channel"`
		Email      sql.NullString `db:"email"`
		ExternalID sql.NullString `db:"external_user_id"`
		Locked     bool           `db:"locked"`
	}
	err := db.Get(&row, `
		SELECT i.channel,
		       u.email,
		       u.external_user_id,
		       COALESCE((c.meta->>'`+MetaLock+`')::boolean, false) AS locked
		FROM conversations c
		JOIN users u ON u.id = c.contact_id
		JOIN inboxes i ON i.id = c.inbox_id
		WHERE c.id = $1`, conversationID)
	if err != nil {
		return false, err
	}
	if row.Locked || row.Channel != "email" {
		return false, nil
	}
	if row.ExternalID.String == WaitingExternalID {
		return true, nil
	}
	team, err := teamEmails(db)
	if err != nil {
		return false, err
	}
	_, ok := team[canon(row.Email.String)]
	return ok, nil
}

// Apply writes the decision when the conversation is not locked.
// It reports whether the contact or the organization changed.
func Apply(db *sqlx.DB, conversationID int, d Decision) (bool, error) {
	if d.ContactID == 0 {
		return false, fmt.Errorf("email assignment has no contact")
	}
	var cur struct {
		ContactID int           `db:"contact_id"`
		OrgID     sql.NullInt64 `db:"organization_id"`
		Locked    bool          `db:"locked"`
	}
	err := db.Get(&cur, `
		SELECT contact_id, organization_id,
		       COALESCE((meta->>'`+MetaLock+`')::boolean, false) AS locked
		FROM conversations WHERE id = $1`, conversationID)
	if err != nil {
		return false, err
	}
	if cur.Locked {
		return false, nil
	}
	nextOrg := sql.NullInt64{Int64: int64(d.OrganizationID), Valid: d.OrganizationID > 0}
	changed := cur.ContactID != d.ContactID || cur.OrgID != nextOrg
	pending := changed
	if !changed {
		// Keep a Slack update that has not been delivered yet.
		if err := db.Get(&pending, `
			SELECT COALESCE((meta->>'`+MetaSlackPending+`')::boolean, false)
			FROM conversations WHERE id = $1`, conversationID); err != nil {
			return false, err
		}
	}
	_, err = db.Exec(`
		UPDATE conversations
		SET contact_id = $1,
		    organization_id = $2,
		    meta = jsonb_set(
		      jsonb_set(COALESCE(meta, '{}'::jsonb), ARRAY[$3], to_jsonb($4::boolean), true),
		      ARRAY[$5], to_jsonb($6::boolean), true
		    ),
		    updated_at = NOW()
		WHERE id = $7
		  AND COALESCE((meta->>'`+MetaLock+`')::boolean, false) = false`,
		d.ContactID, nextOrg, MetaLock, d.Lock, MetaSlackPending, pending, conversationID)
	return changed, err
}

// Lock stops automatic reassignment. A person changed the organization by hand.
func Lock(db *sqlx.DB, conversationUUID string) error {
	_, err := db.Exec(`
		UPDATE conversations
		SET meta = jsonb_set(COALESCE(meta, '{}'::jsonb), ARRAY[$1], 'true'::jsonb, true),
		    updated_at = NOW()
		WHERE uuid = $2`, MetaLock, conversationUUID)
	return err
}

// LoadHeaders returns the stored headers of a conversation, oldest first.
// Messages with no addresses (notes, activity) are left out.
func LoadHeaders(db *sqlx.DB, conversationID int) ([]Header, error) {
	var metas [][]byte
	if err := db.Select(&metas, `
		SELECT meta FROM conversation_messages
		WHERE conversation_id = $1
		ORDER BY created_at, id`, conversationID); err != nil {
		return nil, err
	}
	out := make([]Header, 0, len(metas))
	for _, meta := range metas {
		h := ParseHeader(meta)
		if useful(h) {
			out = append(out, h)
		}
	}
	return out, nil
}

// Backfill reassigns email conversations whose contact is an agent.
// It is idempotent: a locked conversation and a second run stay as they are.
func Backfill(db *sqlx.DB) error {
	if _, err := ensureWaiting(db); err != nil {
		return err
	}
	var ids []struct {
		ID      int `db:"id"`
		InboxID int `db:"inbox_id"`
	}
	if err := db.Select(&ids, `
		SELECT c.id, c.inbox_id
		FROM conversations c
		JOIN inboxes i ON i.id = c.inbox_id
		JOIN users u ON u.id = c.contact_id
		WHERE i.channel = 'email'
		  AND COALESCE((c.meta->>'`+MetaLock+`')::boolean, false) = false
		  AND EXISTS (
		    SELECT 1 FROM users a
		    WHERE a.type = 'agent' AND a.deleted_at IS NULL
		      AND a.email IS NOT NULL AND a.email <> ''
		      AND LOWER(a.email) = LOWER(u.email)
		  )`); err != nil {
		return err
	}
	for _, row := range ids {
		headers, err := LoadHeaders(db, row.ID)
		if err != nil {
			log.Printf("emailassign: conversation %d headers: %v", row.ID, err)
			continue
		}
		// No stored addresses: leave the conversation. Imported mail sometimes has none.
		if len(headers) == 0 {
			continue
		}
		decision, err := Evaluate(db, row.InboxID, headers)
		if err != nil {
			log.Printf("emailassign: conversation %d: %v", row.ID, err)
			continue
		}
		if _, err := Apply(db, row.ID, decision); err != nil {
			log.Printf("emailassign: conversation %d apply: %v", row.ID, err)
		}
	}
	return nil
}

// RootUpdater refreshes one conversation's Slack thread root.
type RootUpdater interface {
	UpdateRoot(ctx context.Context, conversationUUID string) error
}

// RefreshSlackRoots updates Slack roots left pending by an assignment and clears the mark.
func RefreshSlackRoots(ctx context.Context, db *sqlx.DB, roots RootUpdater) {
	var uuids []string
	if err := db.Select(&uuids, `
		SELECT uuid FROM conversations
		WHERE COALESCE((meta->>'`+MetaSlackPending+`')::boolean, false)
		ORDER BY id`); err != nil {
		log.Printf("emailassign: pending slack roots: %v", err)
		return
	}
	for _, uuid := range uuids {
		if ctx.Err() != nil {
			return
		}
		if err := roots.UpdateRoot(ctx, uuid); err != nil {
			log.Printf("emailassign: slack root %s: %v", uuid, err)
			continue
		}
		if _, err := db.Exec(`
			UPDATE conversations
			SET meta = jsonb_set(COALESCE(meta, '{}'::jsonb), ARRAY[$1], 'false'::jsonb, true)
			WHERE uuid = $2`, MetaSlackPending, uuid); err != nil {
			log.Printf("emailassign: clear slack pending %s: %v", uuid, err)
		}
	}
}

func ensureWaiting(db *sqlx.DB) (int, error) {
	var id int
	err := db.Get(&id, `
		INSERT INTO users (type, first_name, external_user_id)
		VALUES ('contact', $1, $2)
		ON CONFLICT (external_user_id) WHERE type = 'contact' AND deleted_at IS NULL AND external_user_id IS NOT NULL
		DO UPDATE SET first_name = EXCLUDED.first_name, email = NULL, updated_at = NOW()
		RETURNING id`, WaitingName, WaitingExternalID)
	return id, err
}

func teamEmails(db *sqlx.DB) (map[string]struct{}, error) {
	var emails []sql.NullString
	if err := db.Select(&emails, `
		SELECT email FROM users
		WHERE type = 'agent' AND deleted_at IS NULL AND email IS NOT NULL AND email <> ''`); err != nil {
		return nil, err
	}
	out := make(map[string]struct{}, len(emails))
	for _, email := range emails {
		if e := canon(email.String); e != "" {
			out[e] = struct{}{}
		}
	}
	return out, nil
}

func inboxEmails(db *sqlx.DB, inboxID int) (map[string]struct{}, error) {
	var raw []sql.NullString
	if err := db.Select(&raw, `
		SELECT email FROM inbox_email_addresses WHERE inbox_id = $1
		UNION
		SELECT "from" FROM inboxes WHERE id = $1`, inboxID); err != nil {
		return nil, err
	}
	out := map[string]struct{}{}
	for _, email := range raw {
		if e := canon(email.String); e != "" {
			out[e] = struct{}{}
		}
	}
	return out, nil
}

func lookup(db *sqlx.DB) func(string) *Contact {
	return func(email string) *Contact {
		email = canon(email)
		if email == "" {
			return nil
		}
		var c Contact
		err := db.Get(&c, `
			SELECT id, COALESCE(email, '') AS email, COALESCE(organization_id, 0) AS organization_id
			FROM users
			WHERE deleted_at IS NULL
			  AND type IN ('contact', 'agent')
			  AND LOWER(email) = $1
			ORDER BY CASE type WHEN 'contact' THEN 0 ELSE 1 END,
			         (organization_id IS NOT NULL) DESC,
			         id
			LIMIT 1`, email)
		if err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				log.Printf("emailassign: lookup %s: %v", email, err)
			}
			return nil
		}
		return &c
	}
}

// AssignmentView is the contact and organization a conversation has after a decision.
type AssignmentView struct {
	ContactID      int           `db:"contact_id"`
	OrganizationID sql.NullInt64 `db:"organization_id"`
	Locked         bool          `db:"locked"`
	Pending        bool          `db:"pending"`
}
