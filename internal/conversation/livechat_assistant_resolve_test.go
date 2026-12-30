package conversation

import (
	"testing"

	"github.com/abhinavxd/libredesk/internal/testutil"
	"github.com/zerodha/logf"
)

func TestResolveLivechatAssistantUserID(t *testing.T) {
	db := testutil.NewDB(t, "livechat_assistant_resolve")
	lo := logf.New(logf.Opts{})
	m := &Manager{db: db, lo: &lo}

	m.livechatAssistantUserID = 99
	got, err := m.resolveLivechatAssistantUserID()
	if err != nil || got != 99 {
		t.Fatalf("configured id: got %d err %v", got, err)
	}

	m.livechatAssistantUserID = 0
	var u1, u2 int
	db.MustExec(`INSERT INTO users (type, first_name, email) VALUES ('ai_assistant', 'A', 'a@test')`)
	db.MustExec(`INSERT INTO users (type, first_name, email) VALUES ('ai_assistant', 'B', 'b@test')`)
	db.QueryRow(`SELECT id FROM users WHERE email = 'a@test'`).Scan(&u1)
	db.QueryRow(`SELECT id FROM users WHERE email = 'b@test'`).Scan(&u2)
	db.MustExec(`INSERT INTO ai_assistants (user_id, enabled) VALUES ($1, true), ($2, true)`, u1, u2)

	got, err = m.resolveLivechatAssistantUserID()
	if err != nil || got != 0 {
		t.Fatalf("multiple assistants: got %d err %v", got, err)
	}

	db.MustExec(`UPDATE ai_assistants SET enabled = false WHERE user_id = $1`, u2)
	got, err = m.resolveLivechatAssistantUserID()
	if err != nil || got != u1 {
		t.Fatalf("single assistant: got %d want %d err %v", got, u1, err)
	}
}
