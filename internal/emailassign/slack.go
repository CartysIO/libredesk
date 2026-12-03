package emailassign

import (
	"context"
	"log"

	"github.com/jmoiron/sqlx"
)

// RootUpdater refreshes one conversation's Slack thread root.
type RootUpdater interface {
	UpdateRoot(ctx context.Context, conversationUUID string) error
}

// RefreshSlackRoots updates Slack roots left pending by an assignment and clears the mark.
func RefreshSlackRoots(ctx context.Context, db *sqlx.DB, roots RootUpdater) {
	var uuids []string
	if err := db.Select(&uuids, `
		SELECT uuid FROM conversations
		WHERE `+metaFlag("meta", MetaSlackPending)+`
		ORDER BY id`); err != nil {
		log.Printf("emailassign: pending slack roots: %v", err)
		return
	}
	for _, uuid := range uuids {
		if ctx.Err() != nil {
			return
		}
		if err := roots.UpdateRoot(ctx, uuid); err != nil {
			log.Printf("emailassign: slack root %s: %v", uuid, err)
			continue
		}
		if _, err := db.Exec(`
			UPDATE conversations
			SET meta = jsonb_set(COALESCE(meta, '{}'::jsonb), ARRAY[$1], 'false'::jsonb, true)
			WHERE uuid = $2`, MetaSlackPending, uuid); err != nil {
			log.Printf("emailassign: clear slack pending %s: %v", uuid, err)
		}
	}
}
