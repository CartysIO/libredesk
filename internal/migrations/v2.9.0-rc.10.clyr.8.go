package migrations

import (
	"github.com/abhinavxd/libredesk/internal/inbox/channel/livechat"
	"github.com/jmoiron/sqlx"
	"github.com/knadh/koanf/v2"
	"github.com/knadh/stuffbin"
)

// V2_9_0_RC10_CLYR8 sets the Clyr branding logo on every livechat inbox (light and dark schemes).
// It is idempotent and leaves non-livechat inboxes unchanged.
func V2_9_0_RC10_CLYR8(db *sqlx.DB, fs stuffbin.FileSystem, ko *koanf.Koanf) error {
	logo := livechat.DefaultBrandingLogoURL
	_, err := db.Exec(`
		UPDATE inboxes
		SET config = jsonb_set(
			jsonb_set(
				jsonb_set(
					jsonb_set(
						jsonb_set(config, '{branding,light,logo_url}', to_jsonb($1::text), true),
						'{branding,dark,logo_url}', to_jsonb($1::text), true),
					'{branding,light,launcher,logo_url}', to_jsonb($1::text), true),
				'{branding,dark,launcher,logo_url}', to_jsonb($1::text), true),
			'{logo_url}', to_jsonb($1::text), true)
		WHERE channel = 'livechat'`, logo)
	return err
}
