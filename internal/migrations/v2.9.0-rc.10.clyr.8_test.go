package migrations

import (
	"testing"

	"github.com/abhinavxd/libredesk/internal/inbox/channel/livechat"
	"github.com/abhinavxd/libredesk/internal/testutil"
)

func TestV2_9_0_RC10_CLYR8LivechatBrandingLogo(t *testing.T) {
	db := testutil.NewDB(t, "migration_clyr_livechat_logo")

	const legacyConfig = `{"logo_url":"","brand_name":"Legacy"}`
	const brandedConfig = `{"branding":{"light":{"logo_url":"https://example.com/old.png","colors":{"primary":"#112233"}},"dark":{"logo_url":""}}}`
	const emailConfig = `{"logo_url":"https://example.com/email.png"}`

	var legacyID, brandedID, emailID int
	db.QueryRow(`INSERT INTO inboxes (name, channel, config) VALUES ('Legacy chat', 'livechat', $1::jsonb) RETURNING id`, legacyConfig).Scan(&legacyID)
	db.QueryRow(`INSERT INTO inboxes (name, channel, config) VALUES ('Branded chat', 'livechat', $1::jsonb) RETURNING id`, brandedConfig).Scan(&brandedID)
	db.QueryRow(`INSERT INTO inboxes (name, channel, config) VALUES ('Mail', 'email', $1::jsonb) RETURNING id`, emailConfig).Scan(&emailID)

	for range 2 {
		if err := V2_9_0_RC10_CLYR8(db, nil, nil); err != nil {
			t.Fatalf("running migration: %v", err)
		}
	}

	var logo string
	expect := livechat.DefaultBrandingLogoURL
	for _, id := range []int{legacyID, brandedID} {
		for _, query := range []string{
			`SELECT config #>> '{branding,light,logo_url}' FROM inboxes WHERE id = $1`,
			`SELECT config #>> '{branding,dark,logo_url}' FROM inboxes WHERE id = $1`,
			`SELECT config #>> '{branding,light,launcher,logo_url}' FROM inboxes WHERE id = $1`,
			`SELECT config #>> '{branding,dark,launcher,logo_url}' FROM inboxes WHERE id = $1`,
		} {
			if err := db.Get(&logo, query, id); err != nil {
				t.Fatal(err)
			}
			if logo != expect {
				t.Fatalf("inbox %d: %s gave %q, want %q", id, query, logo, expect)
			}
		}
	}

	var same bool
	if err := db.Get(&same, `SELECT config = $2::jsonb FROM inboxes WHERE id = $1`, emailID, emailConfig); err != nil {
		t.Fatal(err)
	}
	if !same {
		t.Fatal("email inbox config changed")
	}
}
