package migrations

import (
	"github.com/abhinavxd/libredesk/internal/emailassign"
	"github.com/jmoiron/sqlx"
	"github.com/knadh/koanf/v2"
	"github.com/knadh/stuffbin"
)

// V2_9_0_RC10_CLYR7 moves agent-initiated email conversations in Open to On customer
// when the customer has not replied yet.
func V2_9_0_RC10_CLYR7(db *sqlx.DB, fs stuffbin.FileSystem, ko *koanf.Koanf) error {
	return emailassign.BackfillAgentInitiatedOnCustomer(db)
}
