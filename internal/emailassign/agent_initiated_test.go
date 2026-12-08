package emailassign

import "testing"

func TestAgentInitiatedToCustomer(t *testing.T) {
	dir := Directory{
		Team:  map[string]struct{}{"omer@clyr.io": {}},
		Inbox: map[string]struct{}{"support@clyr.io": {}},
	}
	tests := []struct {
		name     string
		messages []Header
		want     bool
	}{
		{
			name: "agent wrote to customer",
			messages: []Header{{
				From: "omer@clyr.io",
				To:   []string{"karel@customer.com"},
			}},
			want: true,
		},
		{
			name: "customer wrote first",
			messages: []Header{{
				From: "karel@customer.com",
				To:   []string{"support@clyr.io"},
			}},
			want: false,
		},
		{
			name: "agent to support only",
			messages: []Header{{
				From: "omer@clyr.io",
				To:   []string{"support@clyr.io"},
			}},
			want: false,
		},
		{
			name: "inbox from to customer",
			messages: []Header{{
				From: "support@clyr.io",
				To:   []string{"karel@customer.com"},
			}},
			want: false,
		},
		{
			name: "customer only in cc",
			messages: []Header{{
				From: "omer@clyr.io",
				To:   []string{"support@clyr.io"},
				Cc:   []string{"karel@customer.com"},
			}},
			want: false,
		},
		{
			name:     "empty",
			messages: nil,
			want:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := AgentInitiatedToCustomer(tt.messages, dir); got != tt.want {
				t.Fatalf("AgentInitiatedToCustomer() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCustomerRepliedAfterFirst(t *testing.T) {
	dir := Directory{
		Team:  map[string]struct{}{"omer@clyr.io": {}},
		Inbox: map[string]struct{}{"support@clyr.io": {}},
	}
	tests := []struct {
		name     string
		messages []Header
		want     bool
	}{
		{
			name: "only agent copy",
			messages: []Header{{
				From: "omer@clyr.io",
				To:   []string{"karel@customer.com", "support@clyr.io"},
			}},
			want: false,
		},
		{
			name: "customer answered",
			messages: []Header{
				{From: "omer@clyr.io", To: []string{"karel@customer.com"}},
				{From: "karel@customer.com", To: []string{"support@clyr.io"}},
			},
			want: true,
		},
		{
			name: "agent follow up only",
			messages: []Header{
				{From: "omer@clyr.io", To: []string{"karel@customer.com"}},
				{From: "omer@clyr.io", To: []string{"karel@customer.com", "support@clyr.io"}},
			},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CustomerRepliedAfterFirst(tt.messages, dir); got != tt.want {
				t.Fatalf("CustomerRepliedAfterFirst() = %v, want %v", got, tt.want)
			}
		})
	}
}
