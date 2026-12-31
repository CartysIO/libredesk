package migrations

import (
	"testing"

	"github.com/abhinavxd/libredesk/internal/inbox/channel/livechat"
	"github.com/abhinavxd/libredesk/internal/testutil"
)

func TestV2_9_0_RC10_CLYR9LivechatLauncherLogo(t *testing.T) {
	db := testutil.NewDB(t, "migration_clyr_livechat_launcher")
	const legacyConfig = `{"branding":{"light":{"launcher":{"logo_url":"` + livechat.DefaultBrandingLogoURL + `"}},"dark":{"launcher":{"logo_url":"` + livechat.DefaultBrandingLogoURL + `"}}}}`
	const customConfig = `{"branding":{"light":{"launcher":{"logo_url":"https://example.com/custom.png"}},"dark":{"launcher":{"logo_url":""}}}`

	var legacyID, customID int
	if err := db.QueryRow(
		`INSERT INTO inboxes (channel, name, config) VALUES ('livechat', 'legacy', $1::jsonb) RETURNING id`,
		legacyConfig,
	).Scan(&legacyID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(
		`INSERT INTO inboxes (channel, name, config) VALUES ('livechat', 'custom', $1::jsonb) RETURNING id`,
		customConfig,
	).Scan(&customID); err != nil {
		t.Fatal(err)
	}

	if err := V2_9_0_RC10_CLYR9(db, nil, nil); err != nil {
		t.Fatal(err)
	}

	expect := livechat.DefaultLauncherLogoURL
	var light, dark string
	if err := db.QueryRow(
		`SELECT config #>> '{branding,light,launcher,logo_url}' FROM inboxes WHERE id = $1`,
		legacyID,
	).Scan(&light); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(
		`SELECT config #>> '{branding,dark,launcher,logo_url}' FROM inboxes WHERE id = $1`,
		legacyID,
	).Scan(&dark); err != nil {
		t.Fatal(err)
	}
	if light != expect || dark != expect {
		t.Fatalf("legacy inbox launcher logos = %q, %q want %q", light, dark, expect)
	}

	var custom string
	if err := db.QueryRow(
		`SELECT config #>> '{branding,light,launcher,logo_url}' FROM inboxes WHERE id = $1`,
		customID,
	).Scan(&custom); err != nil {
		t.Fatal(err)
	}
	if custom != "https://example.com/custom.png" {
		t.Fatalf("custom launcher logo = %q", custom)
	}

	var interimSVGID int
	if err := db.QueryRow(
		`INSERT INTO inboxes (channel, name, config) VALUES ('livechat', 'interim-svg', $1::jsonb) RETURNING id`,
		`{"branding":{"light":{"launcher":{"logo_url":"/static/public/clyr-launcher-support.svg"}},"dark":{"launcher":{"logo_url":"/static/public/clyr-launcher-support.svg"}}}}`,
	).Scan(&interimSVGID); err != nil {
		t.Fatal(err)
	}
	if err := V2_9_0_RC10_CLYR9(db, nil, nil); err != nil {
		t.Fatal(err)
	}
	var interimLight string
	if err := db.QueryRow(
		`SELECT config #>> '{branding,light,launcher,logo_url}' FROM inboxes WHERE id = $1`,
		interimSVGID,
	).Scan(&interimLight); err != nil {
		t.Fatal(err)
	}
	if interimLight != expect {
		t.Fatalf("interim svg inbox launcher logo = %q want %q", interimLight, expect)
	}
}
