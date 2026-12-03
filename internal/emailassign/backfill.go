package emailassign

import (
	"log"

	"github.com/abhinavxd/libredesk/internal/inbox"
	"github.com/jmoiron/sqlx"
)

// Backfill reassigns every unlocked email conversation whose contact is an agent.
// A thread with no stored addresses has no customer to find, so it moves to the
// waiting contact. A locked conversation and a second run stay as they are.
func Backfill(db *sqlx.DB) error {
	if _, err := ensureWaiting(db); err != nil {
		return err
	}
	var ids []struct {
		ID      int `db:"id"`
		InboxID int `db:"inbox_id"`
	}
	query := `
		SELECT c.id, c.inbox_id
		FROM conversations c
		JOIN inboxes i ON i.id = c.inbox_id
		JOIN users u ON u.id = c.contact_id
		WHERE i.channel = '` + inbox.ChannelEmail + `'
		  AND ` + metaFlag("c.meta", MetaLock) + ` = false
		  AND EXISTS (
		    SELECT 1 FROM users a
		    WHERE a.type = 'agent' AND a.deleted_at IS NULL
		      AND a.email IS NOT NULL AND a.email <> ''
		      AND LOWER(a.email) = LOWER(u.email)
		  )`
	if err := db.Select(&ids, query); err != nil {
		return err
	}
	for _, row := range ids {
		headers, err := LoadHeaders(db, row.ID)
		if err != nil {
			log.Printf("emailassign: conversation %d headers: %v", row.ID, err)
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
