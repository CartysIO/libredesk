package migrations

import (
	"encoding/json"
	"testing"

	"github.com/abhinavxd/libredesk/internal/inbox/channel/livechat"
	"github.com/abhinavxd/libredesk/internal/testutil"
)

func livechatConfigJSON(t *testing.T, cfg livechat.Config) string {
	t.Helper()
	out, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestV2_9_0_RC10_CLYR9LivechatLauncherLogo(t *testing.T) {
	db := testutil.NewDB(t, "migration_clyr_livechat_launcher")

	legacy := livechatConfigJSON(t, livechat.Config{
		Branding: livechat.BrandingSet{
			Light: livechat.Branding{
				Launcher: livechat.BrandingLauncher{
					LogoURL: livechat.DefaultBrandingLogoURL,
				},
			},
			Dark: livechat.Branding{
				Launcher: livechat.BrandingLauncher{
					LogoURL: livechat.DefaultBrandingLogoURL,
				},
			},
		},
	})
	custom := livechatConfigJSON(t, livechat.Config{
		Branding: livechat.BrandingSet{
			Light: livechat.Branding{
				Launcher: livechat.BrandingLauncher{
					LogoURL: "https://example.com/custom.png",
				},
			},
			Dark: livechat.Branding{
				Launcher: livechat.BrandingLauncher{LogoURL: ""},
			},
		},
	})
	interimSVG := livechatConfigJSON(t, livechat.Config{
		Branding: livechat.BrandingSet{
			Light: livechat.Branding{
				Launcher: livechat.BrandingLauncher{
					LogoURL: "/static/public/clyr-launcher-support.svg",
				},
			},
			Dark: livechat.Branding{
				Launcher: livechat.BrandingLauncher{
					LogoURL: "/static/public/clyr-launcher-support.svg",
				},
			},
		},
	})

	var legacyID, customID, interimSVGID int
	if err := db.QueryRow(
		`INSERT INTO inboxes (channel, name, config) VALUES ('livechat', 'legacy', $1::jsonb) RETURNING id`,
		legacy,
	).Scan(&legacyID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(
		`INSERT INTO inboxes (channel, name, config) VALUES ('livechat', 'custom', $1::jsonb) RETURNING id`,
		custom,
	).Scan(&customID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(
		`INSERT INTO inboxes (channel, name, config) VALUES ('livechat', 'interim-svg', $1::jsonb) RETURNING id`,
		interimSVG,
	).Scan(&interimSVGID); err != nil {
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

	var customLogo string
	if err := db.QueryRow(
		`SELECT config #>> '{branding,light,launcher,logo_url}' FROM inboxes WHERE id = $1`,
		customID,
	).Scan(&customLogo); err != nil {
		t.Fatal(err)
	}
	if customLogo != "https://example.com/custom.png" {
		t.Fatalf("custom launcher logo = %q", customLogo)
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
