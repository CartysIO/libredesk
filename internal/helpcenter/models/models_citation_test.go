package models

import "testing"

func TestStarlightArticleURL(t *testing.T) {
	got := StarlightArticleURL("https://knowledge.clyr.io", "integrations", "quickbooks-sync-overview")
	want := "https://knowledge.clyr.io/integrations/quickbooks-sync-overview/"
	if got != want {
		t.Fatalf("StarlightArticleURL = %q, want %q", got, want)
	}
	got = StarlightArticleURL("https://knowledge.clyr.io/", "general", "privacy")
	if got != "https://knowledge.clyr.io/privacy/" {
		t.Fatalf("general collection URL = %q", got)
	}
	if StarlightArticleURL("", "a", "b") != "" || StarlightArticleURL("https://knowledge.clyr.io", "integrations", "") != "" {
		t.Fatal("StarlightArticleURL should reject empty site or article slug")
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
	legacy := ArticleReference{
		HelpCenterSlug: ClyrHelpCenterSlug,
		CollectionSlug: "tutorials",
		Slug:           "card-expense-management-tutorial",
		Locale:         "en",
	}
	if got := legacy.CitationURL("https://desk.example.com", "https://knowledge.clyr.io"); got != want {
		t.Fatalf("legacy Pylon slug citation = %q, want %q", got, want)
	}
	other := ArticleReference{HelpCenterSlug: "support", CollectionSlug: "guides", Slug: "start", Locale: "en"}
	if got := other.CitationURL("https://desk.example.com/", ""); got != "https://desk.example.com/hc/support/en/articles/start" {
		t.Fatalf("CitationURL(other HC) = %q", got)
	}
	ref.CustomDomain = "https://knowledge.clyr.io"
	if got := ref.CitationURL("https://desk.example.com", "https://knowledge.clyr.io"); got != want {
		t.Fatalf("clyr citation should ignore HC custom domain: %q", got)
	}
	missing := ArticleReference{HelpCenterSlug: ClyrHelpCenterSlug, CollectionSlug: "", Slug: "orphan", Locale: "en", CustomDomain: "https://knowledge.clyr.io"}
	if got := missing.CitationURL("https://desk.example.com", "https://knowledge.clyr.io"); got != "https://desk.example.com/hc/clyr/en/articles/orphan" {
		t.Fatalf("fallback should use Libredesk /hc URL, not custom domain host: %q", got)
	}
}
