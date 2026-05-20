package builder

import "testing"

func TestParseFrontMatter(t *testing.T) {
	content := []byte("---\nTitle: Getting Started\nCategory: guides/intro\n---\n# Body\n")
	fm := parseFrontMatter(content)

	if got := fm["title"]; got != "Getting Started" {
		t.Fatalf("expected title to be 'Getting Started', got %q", got)
	}
	if got := fm["category"]; got != "guides/intro" {
		t.Fatalf("expected category to be 'guides/intro', got %q", got)
	}
}

func TestParseFrontMatterWithoutBlock(t *testing.T) {
	content := []byte("# Heading only\n")
	if fm := parseFrontMatter(content); len(fm) != 0 {
		t.Fatalf("expected empty map, got %v", fm)
	}
}

func TestDeriveTitleOrdering(t *testing.T) {
	content := []byte("---\ntitle: Front Matter Title\n---\n# Markdown Heading\n")
	title := deriveTitle(content, "Front Matter Title", "doc-title", "DOC_")
	if title != "Front Matter Title" {
		t.Fatalf("expected front matter title preference, got %q", title)
	}

	content = []byte("# Only Heading\n")
	title = deriveTitle(content, "", "DOC_ONLY_HEADING", "DOC_")
	if title != "Only Heading" {
		t.Fatalf("expected heading derived title, got %q", title)
	}

	title = deriveTitle([]byte("no headings here"), "", "doc_fallback", "DOC_")
	if title != "Doc Fallback" {
		t.Fatalf("expected fallback title 'Doc Fallback', got %q", title)
	}
}

func TestBuildSlugAndNormalizeCategory(t *testing.T) {
	slug := buildSlug("DOC_Example_Page.md", "DOC_")
	if slug != "example-page" {
		t.Fatalf("expected slug 'example-page', got %q", slug)
	}

	category := normalizeCategoryPath("/guides/advanced/")
	if category != "guides/advanced" {
		t.Fatalf("expected normalized category 'guides/advanced', got %q", category)
	}

	if path := normalizeCategoryPath("."); path != "" {
		t.Fatalf("expected '.' to normalize to empty string, got %q", path)
	}
}

func TestBuildSlugSplitsCamelCase(t *testing.T) {
	cases := []struct {
		name     string
		fileName string
		want     string
	}{
		{"PascalCase", "DOC_FeedParsing.md", "feed-parsing"},
		{"camelCase mid-word with acronym", "DOC_MarketerAIFlow.md", "marketer-ai-flow"},
		{"PascalCase joined with underscored acronym", "DOC_MarketerAI_Architecture.md", "marketer-ai-architecture"},
		{"trailing capitalised word", "DOC_NotificationPreferencesApi.md", "notification-preferences-api"},
		{"leading acronym", "DOC_APIDocumentation.md", "api-documentation"},
		{"two acronyms surrounding a word", "DOC_OpenAIService.md", "open-ai-service"},
		{"single acronym word", "DOC_HTTPClient.md", "http-client"},
		{"digits adjacent to caps", "DOC_OAuth2Flow.md", "o-auth2-flow"},
		{"no transform needed", "DOC_already-kebab.md", "already-kebab"},
		{"empty prefix", "FeedParsing.md", "feed-parsing"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := buildSlug(tc.fileName, "DOC_")
			if tc.fileName == "FeedParsing.md" {
				got = buildSlug(tc.fileName, "")
			}
			if got != tc.want {
				t.Fatalf("buildSlug(%q) = %q, want %q", tc.fileName, got, tc.want)
			}
		})
	}
}

func TestMenuKeyIncludesCategoryAndSlug(t *testing.T) {
	if key := menuKey("guides", "intro"); key != "guides|intro" {
		t.Fatalf("unexpected key %q", key)
	}
}
