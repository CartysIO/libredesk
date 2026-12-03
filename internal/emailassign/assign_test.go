package emailassign

import "testing"

func contacts(list ...Contact) func(string) *Contact {
	byEmail := map[string]*Contact{}
	for i := range list {
		c := new(Contact)
		*c = list[i]
		byEmail[canonicalEmail(c.Email)] = c
	}
	return func(email string) *Contact {
		if c, ok := byEmail[canonicalEmail(email)]; ok {
			return c
		}
		return nil
	}
}

func TestDecide(t *testing.T) {
	const waiting = 1
	omer := Contact{ID: 8, Email: "omer@clyr.io", OrganizationID: 13}
	karel := Contact{ID: 20, Email: "karelw@freedominvestmentgroupinc.com", OrganizationID: 50}
	colleague := Contact{ID: 21, Email: "pa@freedominvestmentgroupinc.com", OrganizationID: 50}
	dianne := Contact{ID: 30, Email: "dianne@newleashonlife-usa.org", OrganizationID: 60}
	karelNoOrg := Contact{ID: 20, Email: "karelw@freedominvestmentgroupinc.com"}
	dir := Directory{
		Team:  map[string]struct{}{"omer@clyr.io": {}},
		Inbox: map[string]struct{}{"support@clyr.io": {}},
	}

	tests := []struct {
		name     string
		messages []Header
		lookup   func(string) *Contact
		want     Decision
	}{
		{
			name: "agent wrote first and the to is one customer",
			messages: []Header{{
				From: "omer@clyr.io",
				To:   []string{"karelw@freedominvestmentgroupinc.com"},
				Cc:   []string{"support@clyr.io"},
			}},
			lookup: contacts(omer, karel),
			want:   Decision{ContactID: karel.ID, OrganizationID: karel.OrganizationID, Lock: true},
		},
		{
			name: "customer wrote first",
			messages: []Header{{
				From: "Karel <karelw@freedominvestmentgroupinc.com>",
				To:   []string{"support@clyr.io", "dianne@newleashonlife-usa.org"},
			}},
			lookup: contacts(karel, dianne),
			want:   Decision{ContactID: karel.ID, OrganizationID: karel.OrganizationID, Lock: true},
		},
		{
			name: "customer wrote first and still has no organization",
			messages: []Header{
				{From: "karelw@freedominvestmentgroupinc.com", To: []string{"support@clyr.io"}},
				{From: "dianne@newleashonlife-usa.org", To: []string{"support@clyr.io"}},
			},
			lookup: contacts(karelNoOrg, dianne),
			want:   Decision{ContactID: waiting},
		},
		{
			name: "several recipients one known customer",
			messages: []Header{{
				From: "omer@clyr.io",
				To:   []string{"unknown@example.com", "karelw@freedominvestmentgroupinc.com"},
			}},
			lookup: contacts(omer, karel),
			want:   Decision{ContactID: karel.ID, OrganizationID: karel.OrganizationID, Lock: true},
		},
		{
			name: "same organization keeps the first to",
			messages: []Header{{
				From: "omer@clyr.io",
				To:   []string{"pa@freedominvestmentgroupinc.com", "karelw@freedominvestmentgroupinc.com"},
			}},
			lookup: contacts(omer, colleague, karel),
			want:   Decision{ContactID: colleague.ID, OrganizationID: 50, Lock: true},
		},
		{
			name: "different organizations wait",
			messages: []Header{{
				From: "omer@clyr.io",
				To:   []string{"karelw@freedominvestmentgroupinc.com", "dianne@newleashonlife-usa.org"},
			}},
			lookup: contacts(omer, karel, dianne),
			want:   Decision{ContactID: waiting},
		},
		{
			name: "different organizations resolve when one of them writes",
			messages: []Header{
				{From: "omer@clyr.io", To: []string{"karelw@freedominvestmentgroupinc.com", "dianne@newleashonlife-usa.org"}},
				{From: "dianne@newleashonlife-usa.org", To: []string{"support@clyr.io"}},
			},
			lookup: contacts(omer, karel, dianne),
			want:   Decision{ContactID: dianne.ID, OrganizationID: dianne.OrganizationID, Lock: true},
		},
		{
			name: "a third person does not break an organization tie",
			messages: []Header{
				{From: "omer@clyr.io", To: []string{"karelw@freedominvestmentgroupinc.com", "dianne@newleashonlife-usa.org"}},
				{From: "pa@freedominvestmentgroupinc.com", To: []string{"support@clyr.io"}},
			},
			lookup: contacts(omer, karel, dianne, colleague),
			want:   Decision{ContactID: waiting},
		},
		{
			name: "unknown to waits instead of keeping the agent",
			messages: []Header{{
				From: "omer@clyr.io",
				To:   []string{"unknown@example.com"},
			}},
			lookup: contacts(omer),
			want:   Decision{ContactID: waiting},
		},
		{
			name: "known to without an organization waits",
			messages: []Header{{
				From: "omer@clyr.io",
				To:   []string{"karelw@freedominvestmentgroupinc.com"},
			}},
			lookup: contacts(omer, karelNoOrg),
			want:   Decision{ContactID: waiting},
		},
		{
			name: "later customer when the to names nobody known",
			messages: []Header{
				{From: "omer@clyr.io", To: []string{"unknown@example.com"}},
				{From: "karelw@freedominvestmentgroupinc.com", To: []string{"support@clyr.io"}},
			},
			lookup: contacts(omer, karel),
			want:   Decision{ContactID: karel.ID, OrganizationID: karel.OrganizationID, Lock: true},
		},
		{
			name: "a later customer does not take a team-only thread",
			messages: []Header{
				{From: "omer@clyr.io", To: []string{"support@clyr.io"}},
				{From: "karelw@freedominvestmentgroupinc.com", To: []string{"support@clyr.io"}},
			},
			lookup: contacts(omer, karel),
			want:   Decision{ContactID: omer.ID, OrganizationID: omer.OrganizationID},
		},
		{
			name: "a later customer does not take a thread that only copied them",
			messages: []Header{
				{From: "omer@clyr.io", To: []string{"support@clyr.io"}, Cc: []string{"karelw@freedominvestmentgroupinc.com"}},
				{From: "karelw@freedominvestmentgroupinc.com", To: []string{"support@clyr.io"}},
			},
			lookup: contacts(omer, karel),
			want:   Decision{ContactID: waiting},
		},
		{
			name: "cc keeps the thread off the agent",
			messages: []Header{{
				From: "omer@clyr.io",
				To:   []string{"support@clyr.io"},
				Cc:   []string{"karelw@freedominvestmentgroupinc.com"},
			}},
			lookup: contacts(omer, karel),
			want:   Decision{ContactID: waiting},
		},
		{
			name: "team only thread stays with the agent",
			messages: []Header{{
				From: "omer@clyr.io",
				To:   []string{"support@clyr.io"},
			}},
			lookup: contacts(omer),
			want:   Decision{ContactID: omer.ID, OrganizationID: omer.OrganizationID},
		},
		{
			name: "inbox sender on an internal thread stays with the agent",
			messages: []Header{{
				From: "support@clyr.io",
				To:   []string{"omer@clyr.io"},
			}},
			lookup: contacts(omer),
			want:   Decision{ContactID: omer.ID, OrganizationID: omer.OrganizationID},
		},
		{
			name: "inbox sender to an existing customer",
			messages: []Header{{
				From: "support@clyr.io",
				To:   []string{"karelw@freedominvestmentgroupinc.com"},
			}},
			lookup: contacts(omer, karel),
			want:   Decision{ContactID: karel.ID, OrganizationID: karel.OrganizationID, Lock: true},
		},
		{
			name: "inbox sender with nobody else waits",
			messages: []Header{{
				From: "support@clyr.io",
				To:   []string{"support@clyr.io"},
			}},
			lookup: contacts(omer),
			want:   Decision{ContactID: waiting},
		},
		{
			name:   "no messages",
			lookup: contacts(omer),
			want:   Decision{ContactID: waiting},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Decide(tt.messages, tt.lookup, dir, waiting)
			if got != tt.want {
				t.Fatalf("Decide() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestParseHeader(t *testing.T) {
	h := ParseHeader([]byte(`{"from":["omer@clyr.io"],"to":["karelw@freedominvestmentgroupinc.com"],"cc":["support@clyr.io"],"bcc":[]}`))
	if h.From != "omer@clyr.io" || len(h.To) != 1 || h.To[0] != "karelw@freedominvestmentgroupinc.com" || len(h.Cc) != 1 {
		t.Fatalf("header %+v", h)
	}
	sent := ParseHeader([]byte(`{"send_from":"Omer <omer@clyr.io>","to":"karelw@freedominvestmentgroupinc.com"}`))
	if sent.From != "Omer <omer@clyr.io>" || len(sent.To) != 1 {
		t.Fatalf("outgoing header %+v", sent)
	}
}
