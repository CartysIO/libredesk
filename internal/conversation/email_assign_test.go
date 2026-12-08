package conversation

import (
	"encoding/json"
	"testing"

	"github.com/abhinavxd/libredesk/internal/conversation/models"
	"github.com/abhinavxd/libredesk/internal/dbutil"
	"github.com/abhinavxd/libredesk/internal/emailassign"
	"github.com/abhinavxd/libredesk/internal/inbox"
	"github.com/abhinavxd/libredesk/internal/testutil"
	"github.com/abhinavxd/libredesk/internal/ws"
	"github.com/volatiletech/null/v9"
	"github.com/zerodha/logf"
)

func TestCreateEmailConversationAgentInitiated(t *testing.T) {
	db := testutil.NewDB(t, "create_email_agent_initiated")
	lo := logf.New(logf.Opts{})
	m := &Manager{db: db, lo: &lo, i18n: testutil.NewI18n(t), wsHub: ws.NewHub(&lo, nil)}
	if err := dbutil.ScanSQLFile("queries.sql", &m.q, db, efs); err != nil {
		t.Fatal(err)
	}

	var inboxID int
	if err := db.Get(&inboxID, `INSERT INTO inboxes (name, channel, "from") VALUES ('Mail', $1, 'support@clyr.io') RETURNING id`, inbox.ChannelEmail); err != nil {
		t.Fatal(err)
	}
	db.MustExec(`INSERT INTO inbox_email_addresses (inbox_id, email, kind, verification_status) VALUES ($1, 'support@clyr.io', 'primary', 'verified')`, inboxID)
	db.MustExec(`INSERT INTO users (type, first_name, email) VALUES ('agent', 'Omer', 'omer@clyr.io')`)
	var orgID int
	if err := db.Get(&orgID, `INSERT INTO organizations (name, external_id) VALUES ('Acme', 'team_acme_test') RETURNING id`); err != nil {
		t.Fatal(err)
	}
	var customerID int
	if err := db.Get(&customerID, `INSERT INTO users (type, first_name, email, organization_id) VALUES ('contact', 'Karel', 'karel@customer.com', $1) RETURNING id`, orgID); err != nil {
		t.Fatal(err)
	}
	_ = customerID

	meta, _ := json.Marshal(map[string]any{
		"from": []string{"omer@clyr.io"},
		"to":   []string{"karel@customer.com", "support@clyr.io"},
	})
	in := models.IncomingMessage{
		InboxID: inboxID,
		Channel: inbox.ChannelEmail,
		Subject: "info needed",
		Content: "<p>Please send docs</p>",
		Meta:    meta,
		Contact: models.IncomingContact{ID: customerID, Email: null.StringFrom("karel@customer.com")},
	}

	_, uuid, isNew, err := m.createEmailConversation(in)
	if err != nil || !isNew || uuid == "" {
		t.Fatalf("createEmailConversation: isNew=%v uuid=%q err=%v", isNew, uuid, err)
	}

	conv, err := m.GetConversation(0, uuid, "")
	if err != nil {
		t.Fatal(err)
	}
	if conv.Status.String != models.StatusOnCustomer {
		t.Fatalf("status = %q, want %q", conv.Status.String, models.StatusOnCustomer)
	}
	if !emailassign.MetaBool(conv.Meta, emailassign.MetaAgentInitiatedOutbound) {
		t.Fatal("expected agent_initiated_outbound meta")
	}
	if conv.WaitingSince.Valid {
		t.Fatal("waiting_since should be unset before hooks")
	}

	msg := models.Message{ConversationUUID: uuid, Meta: meta}
	if err := m.ProcessIncomingMessageHooks(msg, true); err != nil {
		t.Fatal(err)
	}
	conv, err = m.GetConversation(0, uuid, "")
	if err != nil {
		t.Fatal(err)
	}
	if conv.WaitingSince.Valid {
		t.Fatal("waiting_since should stay unset for agent-initiated outbound")
	}

	customerMeta, _ := json.Marshal(map[string]any{"from": "karel@customer.com", "to": []string{"support@clyr.io"}})
	in2 := models.IncomingMessage{
		InboxID: inboxID,
		Channel: inbox.ChannelEmail,
		Subject: "help",
		Content: "Hi",
		Meta:    customerMeta,
		Contact: models.IncomingContact{Email: null.StringFrom("karel@customer.com")},
	}
	_, uuid2, isNew2, err := m.createEmailConversation(in2)
	if err != nil || !isNew2 {
		t.Fatalf("customer create: %v", err)
	}
	conv2, err := m.GetConversation(0, uuid2, "")
	if err != nil {
		t.Fatal(err)
	}
	if conv2.Status.String != models.StatusOpen {
		t.Fatalf("customer status = %q", conv2.Status.String)
	}
	msg2 := models.Message{ConversationUUID: uuid2}
	if err := m.ProcessIncomingMessageHooks(msg2, true); err != nil {
		t.Fatal(err)
	}
	conv2, _ = m.GetConversation(0, uuid2, "")
	if !conv2.WaitingSince.Valid {
		t.Fatal("customer-initiated conversation should stamp waiting_since")
	}
}
