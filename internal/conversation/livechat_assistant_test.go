package conversation

import (
	"testing"
	"time"

	imodels "github.com/abhinavxd/libredesk/internal/inbox/models"
)

func TestLivechatInboxEligible(t *testing.T) {
	now := time.Now()
	disabled := now
	cases := []struct {
		name string
		in   imodels.Inbox
		want bool
	}{
		{"livechat enabled", imodels.Inbox{Channel: livechatChannel, Enabled: true}, true},
		{"email", imodels.Inbox{Channel: "email", Enabled: true}, false},
		{"disabled", imodels.Inbox{Channel: livechatChannel, Enabled: false}, false},
		{"deleted", imodels.Inbox{Channel: livechatChannel, Enabled: true, DeletedAt: &disabled}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := livechatInboxEligible(tc.in); got != tc.want {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}
