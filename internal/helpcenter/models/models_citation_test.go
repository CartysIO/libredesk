package models

import "testing"

func TestStarlightArticleURL(t *testing.T) {
	got := StarlightArticleURL("https://knowledge.clyr.io", "integrations", "quickbooks-sync-overview")
	want := "https://knowledge.clyr.io/integrations/quickbooks-sync-overview/"
	if got != want {
		t.Fatalf("StarlightArticleURL = %q, want %q", got, want)
	}
	if StarlightArticleURL("", "a", "b") != "" || StarlightArticleURL("https://knowledge.clyr.io", "", "b") != "" {
		t.Fatal("StarlightArticleURL should reject empty inputs")
	}
}

func TestArticleReferenceCitationURL(t *testing.T) {
	ref := ArticleReference{
		HelpCenterSlug: ClyrHelpCenterSlug,
		CollectionSlug: "card-expenses",
		Slug:           "manage-card-expenses",
		Locale:         "en",
	}
	got := ref.CitationURL("https://desk.example.com", "https://knowledge.clyr.io")
	want := "https://knowledge.clyr.io/card-expenses/manage-card-expenses/"
	if got != want {
		t.Fatalf("CitationURL(clyr) = %q, want %q", got, want)
	}
	other := ArticleReference{HelpCenterSlug: "support", CollectionSlug: "guides", Slug: "start", Locale: "en"}
	if got := other.CitationURL("https://desk.example.com/", ""); got != "https://desk.example.com/hc/support/en/articles/start" {
		t.Fatalf("CitationURL(other HC) = %q", got)
	}
}
