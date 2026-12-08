package emailassign

import (
	"encoding/json"
	"testing"

	"github.com/abhinavxd/libredesk/internal/inbox"
	"github.com/abhinavxd/libredesk/internal/testutil"
)

func TestBackfillAgentInitiatedOnCustomer(t *testing.T) {
	db := testutil.NewDB(t, "emailassign_agent_initiated_backfill")

	var openID, onCustomerID int
	if err := db.Get(&openID, `SELECT id FROM conversation_statuses WHERE name = 'Open'`); err != nil {
		t.Fatal(err)
	}
	if err := db.Get(&onCustomerID, `SELECT id FROM conversation_statuses WHERE name = 'On customer'`); err != nil {
		t.Fatal(err)
	}

	var inboxID int
	if err := db.Get(&inboxID, `INSERT INTO inboxes (name, channel, "from") VALUES ('Mail', $1, 'Support <support@clyr.io>') RETURNING id`, inbox.ChannelEmail); err != nil {
		t.Fatal(err)
	}
	db.MustExec(`INSERT INTO inbox_email_addresses (inbox_id, email, kind, verification_status) VALUES ($1, 'support@clyr.io', 'primary', 'verified')`, inboxID)

	orgID := insertOrg(t, db, "Acme", "team_acme")
	var agentID, customerID int
	if err := db.Get(&agentID, `INSERT INTO users (type, first_name, email) VALUES ('agent', 'Omer', 'omer@clyr.io') RETURNING id`); err != nil {
		t.Fatal(err)
	}
	if err := db.Get(&customerID, `INSERT INTO users (type, first_name, email, organization_id) VALUES ('contact', 'Karel', 'karel@customer.com', $1) RETURNING id`, orgID); err != nil {
		t.Fatal(err)
	}
	_ = agentID

	agentMeta, _ := json.Marshal(map[string]any{"from": []string{"omer@clyr.io"}, "to": []string{"karel@customer.com", "support@clyr.io"}})
	customerMeta, _ := json.Marshal(map[string]any{"from": "karel@customer.com", "to": []string{"support@clyr.io"}})

	insertOpen := func(name string) int {
		t.Helper()
		var convID int
		if err := db.Get(&convID, `INSERT INTO conversations (contact_id, inbox_id, status_id, subject)
			VALUES ($1, $2, $3, $4) RETURNING id`, customerID, inboxID, openID, name); err != nil {
			t.Fatal(err)
		}
		return convID
	}
	insertMsg := func(convID int, meta []byte) {
		t.Helper()
		db.MustExec(`INSERT INTO conversation_messages (conversation_id, type, content, content_type, sender_type, sender_id, meta, status, created_at)
			VALUES ($1, 'incoming', 'hi', 'html', 'contact', $2, $3, 'received', NOW())`, convID, customerID, meta)
	}

	shouldMove := insertOpen("agent outbound")
	insertMsg(shouldMove, agentMeta)

	customerFirst := insertOpen("customer inbound")
	insertMsg(customerFirst, customerMeta)

	replied := insertOpen("customer answered")
	insertMsg(replied, agentMeta)
	insertMsg(replied, customerMeta)

	for range 2 {
		if err := BackfillAgentInitiatedOnCustomer(db); err != nil {
			t.Fatal(err)
		}
	}

	statusOf := func(convID int) string {
		t.Helper()
		var s string
		if err := db.Get(&s, `SELECT s.name FROM conversations c JOIN conversation_statuses s ON s.id = c.status_id WHERE c.id = $1`, convID); err != nil {
			t.Fatal(err)
		}
		return s
	}
	if got := statusOf(shouldMove); got != statusNameOnCustomer {
		t.Fatalf("agent-initiated status = %q, want %q", got, statusNameOnCustomer)
	}
	if got := statusOf(customerFirst); got != statusNameOpen {
		t.Fatalf("customer-initiated status = %q, want Open", got)
	}
	if got := statusOf(replied); got != statusNameOpen {
		t.Fatalf("replied thread status = %q, want Open", got)
	}
}
