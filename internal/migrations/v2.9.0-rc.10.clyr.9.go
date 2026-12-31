package migrations

import (
	"encoding/json"
	"fmt"

	"github.com/abhinavxd/libredesk/internal/inbox/channel/livechat"
	"github.com/jmoiron/sqlx"
	"github.com/knadh/koanf/v2"
	"github.com/knadh/stuffbin"
)

var clyrLegacyLauncherLogoURLs = map[string]struct{}{
	livechat.DefaultBrandingLogoURL:            {},
	"/static/public/clyr-launcher-support.svg": {},
}

func replaceLegacyLauncherLogos(cfg *livechat.Config, launcher string) bool {
	changed := false
	for _, branding := range []*livechat.Branding{&cfg.Branding.Light, &cfg.Branding.Dark} {
		if _, legacy := clyrLegacyLauncherLogoURLs[branding.Launcher.LogoURL]; !legacy {
			continue
		}
		branding.Launcher.LogoURL = launcher
		changed = true
	}
	return changed
}

// V2_9_0_RC10_CLYR9 points livechat launcher logos at the support chat icon.
// Idempotent: replaces the Clyr inbox mark (or interim support SVG) on launcher slots only.
func V2_9_0_RC10_CLYR9(db *sqlx.DB, fs stuffbin.FileSystem, ko *koanf.Koanf) error {
	var rows []struct {
		ID     int             `db:"id"`
		Config json.RawMessage `db:"config"`
	}
	if err := db.Select(&rows, `SELECT id, config FROM inboxes WHERE channel = 'livechat'`); err != nil {
		return err
	}

	launcher := livechat.DefaultLauncherLogoURL
	for _, row := range rows {
		var cfg livechat.Config
		if err := json.Unmarshal(row.Config, &cfg); err != nil {
			return fmt.Errorf("inbox %d: %w", row.ID, err)
		}
		if !replaceLegacyLauncherLogos(&cfg, launcher) {
			continue
		}
		out, err := json.Marshal(cfg)
		if err != nil {
			return fmt.Errorf("inbox %d: %w", row.ID, err)
		}
		if _, err := db.Exec(`UPDATE inboxes SET config = $1 WHERE id = $2`, out, row.ID); err != nil {
			return err
		}
	}
	return nil
}
