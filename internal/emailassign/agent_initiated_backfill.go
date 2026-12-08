package emailassign

import (
	"github.com/abhinavxd/libredesk/internal/inbox"
	"github.com/jmoiron/sqlx"
)

// Status names must match conversation/models and conversation_statuses.name.
const (
	statusNameOpen       = "Open"
	statusNameOnCustomer = "On customer"
)

// BackfillAgentInitiatedOnCustomer moves email conversations in Open whose first message was
// sent by an agent to a customer and who have not received a customer reply yet.
func BackfillAgentInitiatedOnCustomer(db *sqlx.DB) error {
	var rows []struct {
		ID      int `db:"id"`
		InboxID int `db:"inbox_id"`
	}
	if err := db.Select(&rows, `
		SELECT c.id, c.inbox_id
		FROM conversations c
		JOIN inboxes i ON i.id = c.inbox_id
		JOIN conversation_statuses s ON s.id = c.status_id
		WHERE i.channel = $1 AND s.name = $2`, inbox.ChannelEmail, statusNameOpen); err != nil {
		return err
	}
	for _, row := range rows {
		headers, err := LoadHeaders(db, row.ID)
		if err != nil || len(headers) == 0 {
			continue
		}
		dir, err := DirectoryForInbox(db, row.InboxID)
		if err != nil {
			continue
		}
		if !AgentInitiatedToCustomer(headers, dir) || CustomerRepliedAfterFirst(headers, dir) {
			continue
		}
		if _, err := db.Exec(`
			UPDATE conversations
			SET status_id = (SELECT id FROM conversation_statuses WHERE name = $1),
			    waiting_since = NULL,
			    updated_at = NOW()
			WHERE id = $2
			  AND status_id = (SELECT id FROM conversation_statuses WHERE name = $3)`,
			statusNameOnCustomer, row.ID, statusNameOpen); err != nil {
			return err
		}
	}
	return nil
}
