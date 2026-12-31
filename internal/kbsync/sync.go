package kbsync

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/abhinavxd/libredesk/internal/envelope"
	"github.com/abhinavxd/libredesk/internal/helpcenter"
	hcmodels "github.com/abhinavxd/libredesk/internal/helpcenter/models"
	"github.com/abhinavxd/libredesk/internal/stringutil"
	"github.com/jmoiron/sqlx"
	"github.com/zerodha/logf"
)

// Options configures a knowledge base sync run.
type Options struct {
	SourceDir      string
	HelpCenterSlug string
	Locale         string
	PublicURL      string
	AuthorUserID   int64
	DryRun         bool
	CustomDomain   string
	HelpCenterName string
}

// Report summarizes one sync run.
type Report struct {
	CreatedCollections int
	CreatedArticles    int
	UpdatedArticles    int
	Skipped            int
}

// Syncer pushes Starlight docs from a Clyr KB checkout into Libredesk Help Center.
type Syncer struct {
	db   *sqlx.DB
	hc   *helpcenter.Manager
	opts Options
	lo   *logf.Logger
}

// New builds a Syncer.
func New(db *sqlx.DB, hc *helpcenter.Manager, lo *logf.Logger, opts Options) (*Syncer, error) {
	if strings.TrimSpace(opts.SourceDir) == "" {
		return nil, fmt.Errorf("source dir is required")
	}
	if st, err := os.Stat(opts.SourceDir); err != nil || !st.IsDir() {
		return nil, fmt.Errorf("source dir not found: %s", opts.SourceDir)
	}
	if opts.HelpCenterSlug == "" {
		opts.HelpCenterSlug = hcmodels.ClyrHelpCenterSlug
	}
	if opts.Locale == "" {
		opts.Locale = "en"
	}
	if opts.PublicURL == "" {
		opts.PublicURL = "https://knowledge.clyr.io"
	}
	if opts.HelpCenterName == "" {
		opts.HelpCenterName = "Clyr Knowledge Base"
	}
	return &Syncer{db: db, hc: hc, opts: opts, lo: lo}, nil
}

// Run walks the KB checkout and upserts help center content.
func (s *Syncer) Run(ctx context.Context) (Report, error) {
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	var rep Report
	if s.opts.DryRun {
		return s.runDry()
	}
	hcID, err := s.ensureHelpCenter()
	if err != nil {
		return rep, err
	}
	collections := map[string]int{}
	skipped, err := walkSourceDocs(s.opts.SourceDir, func(path string, doc sourceDoc) error {
		return s.importDocFile(hcID, path, doc, collections, &rep)
	})
	rep.Skipped += skipped
	if err != nil {
		return rep, err
	}
	if err := s.deprecateLegacyTutorialArticles(hcID); err != nil {
		return rep, err
	}
	return rep, nil
}

// deprecateLegacyTutorialArticles unpublishes Pylon-era tutorial articles so RAG prefers kb-sync content.
func (s *Syncer) deprecateLegacyTutorialArticles(helpCenterID int) error {
	var ids []int
	err := s.db.Select(&ids, `
		UPDATE help_articles a
		SET status = $3, ai_enabled = false, updated_at = NOW()
		FROM article_collections c
		WHERE a.collection_id = c.id
			AND c.help_center_id = $1
			AND c.slug = $2
			AND a.locale = $4
			AND c.locale = $4
			AND (a.status = $5 OR a.ai_enabled = true)
		RETURNING a.id
	`, helpCenterID, "tutorials", hcmodels.ArticleStatusDraft, s.opts.Locale, hcmodels.ArticleStatusPublished)
	if err != nil {
		return err
	}
	for _, id := range ids {
		s.hc.ReindexArticleSearch(id)
	}
	if len(ids) > 0 {
		s.lo.Info("deprecated legacy tutorial help articles", "count", len(ids))
	}
	return nil
}

func (s *Syncer) runDry() (Report, error) {
	var rep Report
	skipped, err := walkSourceDocs(s.opts.SourceDir, func(_ string, doc sourceDoc) error {
		s.lo.Info("kb-sync dry-run: would upsert article", "collection", doc.Collection, "slug", doc.Slug)
		rep.UpdatedArticles++
		return nil
	})
	rep.Skipped += skipped
	return rep, err
}

func (s *Syncer) importDocFile(hcID int, path string, doc sourceDoc, collections map[string]int, rep *Report) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	meta, body, err := parseMarkdownFile(raw)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if meta.Title != "" {
		doc.Title = meta.Title
	} else {
		doc.Title = strings.ReplaceAll(doc.Slug, "-", " ")
	}
	doc.Description = meta.Description
	doc.BodyMarkdown = rewriteMarkdownLinks(body, s.opts.PublicURL)

	collectionID, ok := collections[doc.Collection]
	if !ok {
		collectionID, err = s.ensureCollection(hcID, doc.Collection, rep)
		if err != nil {
			return err
		}
		collections[doc.Collection] = collectionID
	}
	return s.upsertArticle(hcID, collectionID, doc, rep)
}

func (s *Syncer) ensureHelpCenter() (int, error) {
	existing, err := s.hc.GetHelpCenterBySlug(s.opts.HelpCenterSlug)
	if err == nil {
		return existing.ID, nil
	}
	if envErr, ok := err.(envelope.Error); ok && envErr.ErrorType == envelope.NotFoundError {
		// create below
	} else if err != nil {
		return 0, err
	}
	allowed, err := jsonLocales([]string{s.opts.Locale})
	if err != nil {
		return 0, err
	}
	created, err := s.hc.CreateHelpCenter(helpcenter.HelpCenterRequest{
		Name:            s.opts.HelpCenterName,
		Slug:            s.opts.HelpCenterSlug,
		PageTitle:       s.opts.HelpCenterName,
		MetaDescription: "Clyr product documentation",
		DefaultLocale:   s.opts.Locale,
		AllowedLocales:  allowed,
		Template:        hcmodels.TemplateDocs,
		CustomDomain:    s.opts.CustomDomain,
	})
	if err != nil {
		return 0, err
	}
	s.lo.Info("created help center", "id", created.ID, "slug", created.Slug)
	return created.ID, nil
}

func jsonLocales(locales []string) ([]byte, error) {
	return json.Marshal(locales)
}

func (s *Syncer) ensureCollection(helpCenterID int, slug string, rep *Report) (int, error) {
	var id int
	err := s.db.Get(&id, `
		SELECT id FROM article_collections
		WHERE help_center_id = $1 AND slug = $2 AND locale = $3 AND parent_id IS NULL
	`, helpCenterID, slug, s.opts.Locale)
	if err == nil {
		return id, nil
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	name := strings.ReplaceAll(slug, "-", " ")
	col, err := s.hc.CreateCollection(helpCenterID, helpcenter.CollectionRequest{
		Slug:        slug,
		Locale:      s.opts.Locale,
		Name:        name,
		Description: "",
		IsPublished: true,
	})
	if err != nil {
		return 0, err
	}
	rep.CreatedCollections++
	return col.ID, nil
}

func (s *Syncer) upsertArticle(helpCenterID, collectionID int, doc sourceDoc, rep *Report) error {
	var existingID int
	findErr := s.db.Get(&existingID, `
		SELECT a.id FROM help_articles a
		INNER JOIN article_collections c ON c.id = a.collection_id
		WHERE c.help_center_id = $1 AND c.slug = $2 AND a.slug = $3 AND a.locale = $4
	`, helpCenterID, doc.Collection, doc.Slug, s.opts.Locale)
	htmlContent := stringutil.Markdown2HTML(doc.BodyMarkdown)
	req := helpcenter.ArticleRequest{
		Slug:            doc.Slug,
		Locale:          s.opts.Locale,
		Title:           doc.Title,
		Content:         htmlContent,
		Excerpt:         doc.Description,
		MetaTitle:       doc.Title,
		MetaDescription: doc.Description,
		Status:          hcmodels.ArticleStatusPublished,
		AIEnabled:       true,
		AuthorID:        &s.opts.AuthorUserID,
	}
	if findErr == nil && existingID > 0 {
		_, err := s.hc.UpdateArticle(existingID, req)
		if err != nil {
			return err
		}
		rep.UpdatedArticles++
		return nil
	}
	if findErr != nil && !errors.Is(findErr, sql.ErrNoRows) {
		return findErr
	}
	_, err := s.hc.CreateArticle(collectionID, req)
	if err != nil {
		return err
	}
	rep.CreatedArticles++
	return nil
}
