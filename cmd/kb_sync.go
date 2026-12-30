package main

import (
	"context"
	"log"

	"github.com/abhinavxd/libredesk/internal/kbsync"
	"github.com/jmoiron/sqlx"
	"github.com/knadh/stuffbin"
)

// runKBSync imports Clyr Starlight docs from --kb-source into the Libredesk Help Center (--kb-sync).
func runKBSync(ctx context.Context, db *sqlx.DB, fs stuffbin.FileSystem) {
	source := ko.String("kb-source")
	if source == "" {
		log.Fatal("kb-sync: --kb-source is required (path to clyr-knowledge checkout)")
	}
	authorID := int64(ko.Int("kb-author-id"))
	if authorID == 0 {
		if err := db.Get(&authorID, `
			SELECT id FROM users
			WHERE type = 'agent' AND deleted_at IS NULL AND email LIKE '%@clyr.io'
			ORDER BY id LIMIT 1
		`); err != nil || authorID == 0 {
			log.Fatal("kb-sync: set --kb-author-id to a valid agent user id")
		}
	}
	i18n := initI18n(fs)
	dial := initSSRFControl()
	aiMgr := initAI(ctx, db, i18n, dial)
	defer aiMgr.Close()
	hcMgr := initHelpCenter(db, i18n, aiMgr)
	lo := initLogger("kb-sync")
	syncer, err := kbsync.New(db, hcMgr, lo, kbsync.Options{
		SourceDir:      source,
		HelpCenterSlug: ko.String("kb-help-center-slug"),
		Locale:         ko.String("kb-locale"),
		PublicURL:      ko.String("kb-public-url"),
		CustomDomain:   ko.String("kb-custom-domain"),
		AuthorUserID:   authorID,
		DryRun:         ko.Bool("dry-run"),
	})
	if err != nil {
		log.Fatalf("kb-sync: %v", err)
	}
	rep, err := syncer.Run(ctx)
	if err != nil {
		log.Fatalf("kb-sync: %v", err)
	}
	log.Printf("kb-sync complete: created_collections=%d created_articles=%d updated_articles=%d skipped=%d",
		rep.CreatedCollections, rep.CreatedArticles, rep.UpdatedArticles, rep.Skipped)
}
