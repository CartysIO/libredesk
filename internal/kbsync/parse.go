package kbsync

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// ErrSkipDoc marks KB files that should not be imported (for example the Starlight 404 page).
var ErrSkipDoc = errors.New("skip doc")

const docsContentDir = "src/content/docs"

type docFrontmatter struct {
	Title       string `yaml:"title"`
	Description string `yaml:"description"`
}

type sourceDoc struct {
	RelativePath string // e.g. card-expenses/capture-receipts.md
	Collection   string
	Slug         string
	Title        string
	Description  string
	BodyMarkdown string
}

// parseMarkdownFile splits Starlight frontmatter and body from a KB markdown file.
func parseMarkdownFile(content []byte) (docFrontmatter, string, error) {
	text := strings.TrimSpace(string(content))
	if !strings.HasPrefix(text, "---") {
		return docFrontmatter{}, text, nil
	}
	rest := strings.TrimPrefix(text, "---")
	rest = strings.TrimLeft(rest, "\n")
	idx := strings.Index(rest, "\n---")
	if idx < 0 {
		return docFrontmatter{}, "", fmt.Errorf("unclosed frontmatter")
	}
	rawMeta := rest[:idx]
	body := strings.TrimSpace(rest[idx+len("\n---"):])
	var meta docFrontmatter
	if err := yaml.Unmarshal([]byte(rawMeta), &meta); err != nil {
		return docFrontmatter{}, "", fmt.Errorf("frontmatter: %w", err)
	}
	return meta, body, nil
}

// docFromPath maps a file path under the KB checkout to collection and slug.
func docFromPath(root, path string) (sourceDoc, error) {
	rel, err := filepath.Rel(filepath.Join(root, docsContentDir), path)
	if err != nil {
		return sourceDoc{}, err
	}
	rel = filepath.ToSlash(rel)
	if !strings.HasSuffix(strings.ToLower(rel), ".md") {
		return sourceDoc{}, fmt.Errorf("not markdown: %s", rel)
	}
	base := strings.TrimSuffix(rel, filepath.Ext(rel))
	if base == "404" {
		return sourceDoc{}, fmt.Errorf("%w: 404 page", ErrSkipDoc)
	}
	parts := strings.Split(base, "/")
	var collection, slug string
	switch len(parts) {
	case 1:
		collection = "general"
		slug = parts[0]
	case 2:
		collection = parts[0]
		slug = parts[1]
	default:
		return sourceDoc{}, fmt.Errorf("unsupported path depth: %s", rel)
	}
	return sourceDoc{RelativePath: rel, Collection: collection, Slug: slug}, nil
}

// rewriteMarkdownLinks turns root-relative Clyr KB links and asset paths into absolute URLs.
func rewriteMarkdownLinks(md, publicURL string) string {
	publicURL = strings.TrimRight(publicURL, "/")
	lines := strings.Split(md, "\n")
	for i, line := range lines {
		line = strings.ReplaceAll(line, "](/", "]("+publicURL+"/")
		line = strings.ReplaceAll(line, "](../../../assets/", "]("+publicURL+"/assets/")
		line = strings.ReplaceAll(line, "](../../assets/", "]("+publicURL+"/assets/")
		line = strings.ReplaceAll(line, "](../assets/", "]("+publicURL+"/assets/")
		lines[i] = line
	}
	return strings.Join(lines, "\n")
}
