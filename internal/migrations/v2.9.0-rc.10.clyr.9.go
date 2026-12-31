package migrations

import (
	"encoding/json"
	"fmt"

	"github.com/abhinavxd/libredesk/internal/inbox/channel/livechat"
	"github.com/jmoiron/sqlx"
	"github.com/knadh/koanf/v2"
	"github.com/knadh/stuffbin"
)

// V2_9_0_RC10_CLYR9 switches livechat launcher logos from the inbox mark to the support chat icon.
// Idempotent: only replaces the legacy inbox logo on launcher slots.
func V2_9_0_RC10_CLYR9(db *sqlx.DB, fs stuffbin.FileSystem, ko *koanf.Koanf) error {
	var rows []struct {
		ID     int             `db:"id"`
		Config json.RawMessage `db:"config"`
	}
	if err := db.Select(&rows, `SELECT id, config FROM inboxes WHERE channel = 'livechat'`); err != nil {
		return err
	}

	legacy := livechat.DefaultBrandingLogoURL
	launcher := livechat.DefaultLauncherLogoURL
	for _, row := range rows {
		var cfg livechat.Config
		if err := json.Unmarshal(row.Config, &cfg); err != nil {
			return fmt.Errorf("inbox %d: %w", row.ID, err)
		}
		changed := false
		if cfg.Branding.Light.Launcher.LogoURL == legacy {
			cfg.Branding.Light.Launcher.LogoURL = launcher
			changed = true
		}
		if cfg.Branding.Dark.Launcher.LogoURL == legacy {
			cfg.Branding.Dark.Launcher.LogoURL = launcher
			changed = true
		}
		if !changed {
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