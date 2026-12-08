package emailassign

import (
	"database/sql"
	"errors"
	"fmt"
	"log"

	"github.com/abhinavxd/libredesk/internal/inbox"
	"github.com/jmoiron/sqlx"
)

// metaFlag is the SQL expression for a boolean stored in a jsonb meta column.
func metaFlag(column, key string) string {
	return "COALESCE((" + column + "->>'" + key + "')::boolean, false)"
}

// Evaluate loads the team, the inbox addresses and the waiting contact, then decides.
// messages are oldest first and already include the message being ingested.
func Evaluate(db *sqlx.DB, inboxID int, messages []Header) (Decision, error) {
	decision, _, err := EvaluateWithDirectory(db, inboxID, messages)
	return decision, err
}

// EvaluateWithDirectory is Evaluate and also returns the inbox directory for header rules.
func EvaluateWithDirectory(db *sqlx.DB, inboxID int, messages []Header) (Decision, Directory, error) {
	waitingID, err := ensureWaiting(db)
	if err != nil {
		return Decision{}, Directory{}, err
	}
	dir, err := DirectoryForInbox(db, inboxID)
	if err != nil {
		return Decision{}, Directory{}, err
	}
	return Decide(messages, lookup(db), dir, waitingID), dir, nil
}

// BlocksDomainMatch reports whether email belongs to an agent or to this inbox.
// Those addresses do not receive an organization from their domain.
func BlocksDomainMatch(db *sqlx.DB, inboxID int, email string) (bool, error) {
	email = canonicalEmail(email)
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
		       `+metaFlag("c.meta", MetaLock)+` AS locked
		FROM conversations c
		JOIN users u ON u.id = c.contact_id
		JOIN inboxes i ON i.id = c.inbox_id
		WHERE c.id = $1`, conversationID)
	if err != nil {
		return false, err
	}
	if row.Locked || row.Channel != inbox.ChannelEmail {
		return false, nil
	}
	if row.ExternalID.String == WaitingExternalID {
		return true, nil
	}
	team, err := teamEmails(db)
	if err != nil {
		return false, err
	}
	_, ok := team[canonicalEmail(row.Email.String)]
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
		       `+metaFlag("meta", MetaLock)+` AS locked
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
			SELECT `+metaFlag("meta", MetaSlackPending)+`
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
		  AND `+metaFlag("meta", MetaLock)+` = false`,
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
		if HasAddress(h) {
			out = append(out, h)
		}
	}
	return out, nil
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
		if e := canonicalEmail(email.String); e != "" {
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
		if e := canonicalEmail(email.String); e != "" {
			out[e] = struct{}{}
		}
	}
	return out, nil
}

func lookup(db *sqlx.DB) func(string) *Contact {
	return func(email string) *Contact {
		email = canonicalEmail(email)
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
