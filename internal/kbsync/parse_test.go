package kbsync

import (
	"errors"
	"strings"
	"testing"
)

func TestParseMarkdownFile(t *testing.T) {
	raw := `---
title: Capture receipts
description: All the ways
---
Hello **world**.`
	meta, body, err := parseMarkdownFile([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if meta.Title != "Capture receipts" || meta.Description != "All the ways" {
		t.Fatalf("meta: %+v", meta)
	}
	if body != "Hello **world**." {
		t.Fatalf("body: %q", body)
	}
}

func TestDocFromPathSkips404(t *testing.T) {
	_, err := docFromPath("/repo", "/repo/src/content/docs/404.md")
	if err == nil || !errors.Is(err, ErrSkipDoc) {
		t.Fatalf("want ErrSkipDoc, got %v", err)
	}
}

func TestDocFromPath(t *testing.T) {
	root := "/repo"
	doc, err := docFromPath(root, "/repo/src/content/docs/card-expenses/capture-receipts.md")
	if err != nil {
		t.Fatal(err)
	}
	if doc.Collection != "card-expenses" || doc.Slug != "capture-receipts" {
		t.Fatalf("got %+v", doc)
	}
}

func TestRewriteMarkdownLinks(t *testing.T) {
	in := "See [Amex](/card-expenses/amex/) and ![x](../../../assets/a.png)"
	out := rewriteMarkdownLinks(in, "https://knowledge.clyr.io")
	wantSub := "https://knowledge.clyr.io/card-expenses/amex/"
	if !strings.Contains(out, wantSub) || !strings.Contains(out, "https://knowledge.clyr.io/assets/a.png") {
		t.Fatalf("got %q", out)
	}
}
