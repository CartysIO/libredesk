package kbsync

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/abhinavxd/libredesk/internal/helpcenter"
	"github.com/abhinavxd/libredesk/internal/testutil"
	"github.com/zerodha/logf"
)

func testKBCheckout(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, docsContentDir, "guides")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := `---
title: Hello Clyr
description: A short guide
---
See [other](/guides/other).`
	if err := os.WriteFile(filepath.Join(dir, "hello.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	skipDir := filepath.Join(root, docsContentDir)
	if err := os.WriteFile(filepath.Join(skipDir, "404.md"), []byte("---\ntitle: Missing\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestSyncerRunImportsHelpCenter(t *testing.T) {
	db := testutil.NewDB(t, "kbsync")
	var authorID int64
	if err := db.Get(&authorID, `
		INSERT INTO users (type, first_name, last_name, email)
		VALUES ('agent', 'KB', 'Sync', 'kb-sync@test.clyr.io') RETURNING id
	`); err != nil {
		t.Fatal(err)
	}

	lo := logf.New(logf.Opts{})
	hcMgr, err := helpcenter.New(helpcenter.Opts{DB: db, Lo: &lo, I18n: testutil.NewI18n(t)})
	if err != nil {
		t.Fatal(err)
	}
	root := testKBCheckout(t)
	syncer, err := New(db, hcMgr, &lo, Options{
		SourceDir:      root,
		HelpCenterSlug: "kbsync-test",
		Locale:         "en",
		PublicURL:      "https://knowledge.clyr.io",
		AuthorUserID:   authorID,
	})
	if err != nil {
		t.Fatal(err)
	}

	rep, err := syncer.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if rep.CreatedCollections != 1 || rep.CreatedArticles != 1 || rep.Skipped != 1 {
		t.Fatalf("first run report: %+v", rep)
	}
	var customDomain string
	if err := db.Get(&customDomain, `SELECT custom_domain FROM help_centers WHERE slug = $1`, "kbsync-test"); err != nil {
		t.Fatal(err)
	}
	if customDomain != "" {
		t.Fatalf("kb-sync must not set help center custom_domain by default, got %q", customDomain)
	}

	var title string
	var aiEnabled bool
	var content string
	err = db.QueryRow(`
		SELECT a.title, a.ai_enabled, a.content FROM help_articles a
		INNER JOIN article_collections c ON c.id = a.collection_id
		INNER JOIN help_centers hc ON hc.id = c.help_center_id
		WHERE hc.slug = $1 AND c.slug = 'guides' AND a.slug = 'hello'
	`, "kbsync-test").Scan(&title, &aiEnabled, &content)
	if err != nil {
		t.Fatal(err)
	}
	if title != "Hello Clyr" || !aiEnabled {
		t.Fatalf("article: title=%q ai=%v", title, aiEnabled)
	}
	if !strings.Contains(content, "https://knowledge.clyr.io/guides/other") {
		t.Fatalf("expected rewritten link in content: %q", content)
	}

	rep2, err := syncer.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if rep2.UpdatedArticles != 1 || rep2.CreatedArticles != 0 {
		t.Fatalf("second run should update: %+v", rep2)
	}
}

func TestSyncerDryRun(t *testing.T) {
	db := testutil.NewDB(t, "kbsync_dry")
	lo := logf.New(logf.Opts{})
	hcMgr, err := helpcenter.New(helpcenter.Opts{DB: db, Lo: &lo, I18n: testutil.NewI18n(t)})
	if err != nil {
		t.Fatal(err)
	}
	syncer, err := New(db, hcMgr, &lo, Options{
		SourceDir:    testKBCheckout(t),
		DryRun:       true,
		AuthorUserID: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	rep, err := syncer.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if rep.UpdatedArticles != 1 || rep.Skipped != 1 {
		t.Fatalf("dry run: %+v", rep)
	}
	var count int
	if err := db.Get(&count, `SELECT COUNT(*) FROM help_centers WHERE slug = 'clyr'`); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("dry run should not write help center")
	}
}
