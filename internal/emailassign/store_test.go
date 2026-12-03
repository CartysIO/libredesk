package emailassign

import (
	"testing"

	"github.com/abhinavxd/libredesk/internal/testutil"
)

func TestBackfillMovesAgentThreadToCustomer(t *testing.T) {
	db := testutil.NewDB(t, "emailassign_backfill")
	freedom := insertOrg(t, db, "Freedom Investment Group", "team_freedom")
	buresh := insertOrg(t, db, "Buresh Building Systems", "team_buresh")
	db.MustExec(`INSERT INTO users (type, first_name, last_name, email) VALUES ('agent', 'Omer', 'Menashe', 'omer@clyr.io')`)
	var omerID, karelID int
	if err := db.Get(&omerID, `INSERT INTO users (type, first_name, last_name, email, organization_id) VALUES ('contact', 'Omer', 'Menashe', 'omer@clyr.io', $1) RETURNING id`, buresh); err != nil {
		t.Fatal(err)
	}
	if err := db.Get(&karelID, `INSERT INTO users (type, first_name, email, organization_id) VALUES ('contact', 'Karel', 'karelw@freedominvestmentgroupinc.com', $1) RETURNING id`, freedom); err != nil {
		t.Fatal(err)
	}
	var inboxID int
	if err := db.Get(&inboxID, `INSERT INTO inboxes (name, channel, "from") VALUES ('support', 'email', 'support@clyr.io') RETURNING id`); err != nil {
		t.Fatal(err)
	}
	db.MustExec(`INSERT INTO inbox_email_addresses (inbox_id, email, kind, verification_status) VALUES ($1, 'support@clyr.io', 'primary', 'verified')`, inboxID)

	var convID int
	if err := db.Get(&convID, `
		INSERT INTO conversations (contact_id, inbox_id, status_id, organization_id, subject)
		VALUES ($1, $2, (SELECT id FROM conversation_statuses WHERE name = 'Open'), $3, 'ACWA') RETURNING id`, omerID, inboxID, buresh); err != nil {
		t.Fatal(err)
	}
	db.MustExec(`
		INSERT INTO conversation_messages (type, status, conversation_id, content, text_content, sender_id, sender_type, meta)
		VALUES ('incoming', 'received', $1, 'hi', 'hi', $2, 'contact', $3)`,
		convID, omerID, `{"from":["omer@clyr.io"],"to":["karelw@freedominvestmentgroupinc.com"],"cc":["support@clyr.io"],"bcc":[]}`)

	// A conversation already on a customer is left alone, even when an agent is on the thread.
	var customerConv int
	if err := db.Get(&customerConv, `
		INSERT INTO conversations (contact_id, inbox_id, status_id, organization_id, subject)
		VALUES ($1, $2, (SELECT id FROM conversation_statuses WHERE name = 'Open'), $3, 'already') RETURNING id`, karelID, inboxID, freedom); err != nil {
		t.Fatal(err)
	}

	// A hand-set organization on an agent thread is locked and stays there.
	var lockedConv int
	if err := db.Get(&lockedConv, `
		INSERT INTO conversations (contact_id, inbox_id, status_id, organization_id, subject, meta)
		VALUES ($1, $2, (SELECT id FROM conversation_statuses WHERE name = 'Open'), $3, 'locked', '{"contact_assignment_locked": true}') RETURNING id`, omerID, inboxID, freedom); err != nil {
		t.Fatal(err)
	}
	db.MustExec(`
		INSERT INTO conversation_messages (type, status, conversation_id, content, text_content, sender_id, sender_type, meta)
		VALUES ('incoming', 'received', $1, 'hi', 'hi', $2, 'contact', $3)`,
		lockedConv, omerID, `{"from":["omer@clyr.io"],"to":["karelw@freedominvestmentgroupinc.com"]}`)

	for range 2 {
		if err := Backfill(db); err != nil {
			t.Fatal(err)
		}
	}

	got := readAssignment(t, db, convID)
	if got.ContactID != karelID || !got.OrganizationID.Valid || int(got.OrganizationID.Int64) != freedom || !got.Locked || !got.Pending {
		t.Fatalf("agent thread = %+v, want karel %d org %d locked pending", got, karelID, freedom)
	}
	if got := readAssignment(t, db, customerConv); got.ContactID != karelID || !got.OrganizationID.Valid || int(got.OrganizationID.Int64) != freedom {
		t.Fatalf("customer thread changed: %+v", got)
	}
	if got := readAssignment(t, db, lockedConv); got.ContactID != omerID || !got.Locked {
		t.Fatalf("locked thread changed: %+v", got)
	}

	var waiting int
	if err := db.Get(&waiting, `SELECT COUNT(*) FROM users WHERE external_user_id = $1 AND email IS NULL AND first_name = $2`, WaitingExternalID, WaitingName); err != nil {
		t.Fatal(err)
	}
	if waiting != 1 {
		t.Fatalf("waiting contacts = %d", waiting)
	}
}

func TestBackfillTeamOnlyStaysWithAgent(t *testing.T) {
	db := testutil.NewDB(t, "emailassign_team_only")
	buresh := insertOrg(t, db, "Buresh Building Systems", "team_buresh")
	db.MustExec(`INSERT INTO users (type, first_name, email) VALUES ('agent', 'Omer', 'omer@clyr.io')`)
	var omerID int
	if err := db.Get(&omerID, `INSERT INTO users (type, first_name, email, organization_id) VALUES ('contact', 'Omer', 'omer@clyr.io', $1) RETURNING id`, buresh); err != nil {
		t.Fatal(err)
	}
	var inboxID, convID int
	if err := db.Get(&inboxID, `INSERT INTO inboxes (name, channel, "from") VALUES ('support', 'email', 'support@clyr.io') RETURNING id`); err != nil {
		t.Fatal(err)
	}
	if err := db.Get(&convID, `
		INSERT INTO conversations (contact_id, inbox_id, status_id, organization_id)
		VALUES ($1, $2, (SELECT id FROM conversation_statuses WHERE name = 'Open'), $3) RETURNING id`, omerID, inboxID, buresh); err != nil {
		t.Fatal(err)
	}
	db.MustExec(`
		INSERT INTO conversation_messages (type, status, conversation_id, content, text_content, sender_id, sender_type, meta)
		VALUES ('incoming', 'received', $1, 'hi', 'hi', $2, 'contact', '{"from":["omer@clyr.io"],"to":["support@clyr.io"]}')`, convID, omerID)

	if err := Backfill(db); err != nil {
		t.Fatal(err)
	}
	got := readAssignment(t, db, convID)
	if got.ContactID != omerID || got.Locked || !got.OrganizationID.Valid || int(got.OrganizationID.Int64) != buresh {
		t.Fatalf("team-only = %+v, want agent %d org %d unlocked", got, omerID, buresh)
	}
}

func TestBackfillWithoutHeadersWaits(t *testing.T) {
	db := testutil.NewDB(t, "emailassign_no_headers")
	buresh := insertOrg(t, db, "Buresh Building Systems", "team_buresh")
	db.MustExec(`INSERT INTO users (type, first_name, email) VALUES ('agent', 'Omer', 'omer@clyr.io')`)
	var omerID int
	if err := db.Get(&omerID, `INSERT INTO users (type, first_name, email, organization_id) VALUES ('contact', 'Omer', 'omer@clyr.io', $1) RETURNING id`, buresh); err != nil {
		t.Fatal(err)
	}
	var inboxID, convID int
	if err := db.Get(&inboxID, `INSERT INTO inboxes (name, channel, "from") VALUES ('support', 'email', 'support@clyr.io') RETURNING id`); err != nil {
		t.Fatal(err)
	}
	if err := db.Get(&convID, `
		INSERT INTO conversations (contact_id, inbox_id, status_id, organization_id)
		VALUES ($1, $2, (SELECT id FROM conversation_statuses WHERE name = 'Open'), $3) RETURNING id`, omerID, inboxID, buresh); err != nil {
		t.Fatal(err)
	}
	db.MustExec(`
		INSERT INTO conversation_messages (type, status, conversation_id, content, text_content, sender_id, sender_type)
		VALUES ('incoming', 'received', $1, 'hi', 'hi', $2, 'contact')`, convID, omerID)

	if err := Backfill(db); err != nil {
		t.Fatal(err)
	}
	got := readAssignment(t, db, convID)
	var waitingID int
	if err := db.Get(&waitingID, `SELECT id FROM users WHERE external_user_id = $1 AND email IS NULL`, WaitingExternalID); err != nil {
		t.Fatal(err)
	}
	if got.ContactID != waitingID || got.Locked || got.OrganizationID.Valid {
		t.Fatalf("headerless thread = %+v, want waiting contact %d with no organization", got, waitingID)
	}
}

func insertOrg(t *testing.T, db interface {
	Get(any, string, ...any) error
}, name, externalID string) int {
	t.Helper()
	var id int
	if err := db.Get(&id, `INSERT INTO organizations (name, external_id) VALUES ($1, $2) RETURNING id`, name, externalID); err != nil {
		t.Fatal(err)
	}
	return id
}

func readAssignment(t *testing.T, db interface {
	Get(any, string, ...any) error
}, conversationID int) AssignmentView {
	t.Helper()
	var got AssignmentView
	if err := db.Get(&got, `
		SELECT contact_id, organization_id,
		       COALESCE((meta->>'contact_assignment_locked')::boolean, false) AS locked,
		       COALESCE((meta->>'contact_assignment_slack_pending')::boolean, false) AS pending
		FROM conversations WHERE id = $1`, conversationID); err != nil {
		t.Fatal(err)
	}
	return got
}
