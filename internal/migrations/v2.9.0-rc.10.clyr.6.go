package migrations

import (
	"github.com/abhinavxd/libredesk/internal/emailassign"
	"github.com/jmoiron/sqlx"
	"github.com/knadh/koanf/v2"
	"github.com/knadh/stuffbin"
)

// V2_9_0_RC10_CLYR6 moves email conversations off a support agent and onto the customer
// the thread is about. A fresh database only gains the shared waiting contact.
func V2_9_0_RC10_CLYR6(db *sqlx.DB, fs stuffbin.FileSystem, ko *koanf.Koanf) error {
	return emailassign.Backfill(db)
}
