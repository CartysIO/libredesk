package emailassign

import (
	"github.com/abhinavxd/libredesk/internal/inbox"
	"github.com/jmoiron/sqlx"
)

// AgentInitiatedToCustomer reports whether the oldest message is a support agent writing to
// at least one address that is not on the team and not an inbox address. An empty slice
// or a customer-sent first message returns false.
func AgentInitiatedToCustomer(messages []Header, dir Directory) bool {
	if len(messages) == 0 {
		return false
	}
	first := messages[0]
	from := canonicalEmail(first.From)
	if from == "" || !dir.agent(from) {
		return false
	}
	for _, addr := range first.To {
		if dir.outside(canonicalEmail(addr)) {
			return true
		}
	}
	return false
}

// CustomerRepliedAfterFirst reports whether any message after the first has a From address
// outside the support team and inbox. messages must be oldest first.
func CustomerRepliedAfterFirst(messages []Header, dir Directory) bool {
	for _, msg := range messages[1:] {
		if dir.outside(canonicalEmail(msg.From)) {
			return true
		}
	}
	return false
}

// DirectoryForInbox loads the support team and inbox addresses for Decide-style checks.
func DirectoryForInbox(db *sqlx.DB, inboxID int) (Directory, error) {
	team, err := teamEmails(db)
	if err != nil {
		return Directory{}, err
	}
	inbox, err := inboxEmails(db, inboxID)
	if err != nil {
		return Directory{}, err
	}
	return Directory{Team: team, Inbox: inbox}, nil
}

const statusOnCustomer = "On customer"
const statusOpen = "Open"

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
		WHERE i.channel = $1 AND s.name = $2`, inbox.ChannelEmail, statusOpen); err != nil {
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
			statusOnCustomer, row.ID, statusOpen); err != nil {
			return err
		}
	}
	return nil
}
