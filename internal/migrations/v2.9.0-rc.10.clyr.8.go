package migrations

import (
	"encoding/json"
	"fmt"

	"github.com/abhinavxd/libredesk/internal/inbox/channel/livechat"
	"github.com/jmoiron/sqlx"
	"github.com/knadh/koanf/v2"
	"github.com/knadh/stuffbin"
)

// V2_9_0_RC10_CLYR8 sets the Clyr branding logo on every livechat inbox (light and dark schemes).
// It is idempotent and leaves non-livechat inboxes unchanged.
func V2_9_0_RC10_CLYR8(db *sqlx.DB, fs stuffbin.FileSystem, ko *koanf.Koanf) error {
	var rows []struct {
		ID     int             `db:"id"`
		Config json.RawMessage `db:"config"`
	}
	if err := db.Select(&rows, `SELECT id, config FROM inboxes WHERE channel = 'livechat'`); err != nil {
		return err
	}

	logo := livechat.DefaultBrandingLogoURL
	for _, row := range rows {
		var cfg livechat.Config
		if err := json.Unmarshal(row.Config, &cfg); err != nil {
			return fmt.Errorf("inbox %d: %w", row.ID, err)
		}
		cfg.Branding.Light.LogoURL = logo
		cfg.Branding.Dark.LogoURL = logo
		cfg.Branding.Light.Launcher.LogoURL = logo
		cfg.Branding.Dark.Launcher.LogoURL = logo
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
