package builder

import (
	"strings"
	"testing"
)

func TestBuildSectionsCreatesHierarchies(t *testing.T) {
	records := []menuRecord{
		{CategoryPath: "", Slug: "build-readme", Title: "System Overview"},
		{CategoryPath: "guides", Slug: "index", Title: "Guides Home"},
		{CategoryPath: "guides/advanced", Slug: "index", Title: "Advanced Home"},
		{CategoryPath: "guides/advanced", Slug: "deep-dive", Title: "Deep Dive"},
	}

	sections := buildSections(records)
	if len(sections) != 2 {
		t.Fatalf("expected 2 sections, got %d", len(sections))
	}

	general := sections[0]
	if general.Title != "General" {
		t.Fatalf("expected first section to be 'General', got %q", general.Title)
	}
	if len(general.Items) != 1 || general.Items[0].Slug != "build-readme" {
		t.Fatalf("expected general section to contain build-readme item, got %+v", general.Items)
	}

	guides := sections[1]
	if guides.Title != "Guides" {
		t.Fatalf("expected second section title 'Guides', got %q", guides.Title)
	}
	if len(guides.Items) != 1 || guides.Items[0].Slug != "index" {
		t.Fatalf("expected guides root item to be index, got %+v", guides.Items)
	}
	if len(guides.Children) != 1 {
		t.Fatalf("expected one child under guides, got %d", len(guides.Children))
	}
	sub := guides.Children[0]
	if sub.Title != "Advanced" {
		t.Fatalf("expected child title 'Advanced', got %q", sub.Title)
	}
	if len(sub.Items) != 2 {
		t.Fatalf("expected two items in child, got %d", len(sub.Items))
	}
	if sub.Items[0].Slug != "index" {
		t.Fatalf("expected index to be first within child, got %q", sub.Items[0].Slug)
	}
}

func TestBuildSectionsSupportsArbitraryDepth(t *testing.T) {
	records := []menuRecord{
		{CategoryPath: "services/feed/download", Slug: "feed-parsing", Title: "Feed Parsing"},
		{CategoryPath: "services/feed/generate", Slug: "feed-generation", Title: "Feed Generation"},
		{CategoryPath: "services/feed", Slug: "feed-services", Title: "Feed Services"},
		{CategoryPath: "services/logging", Slug: "superuser-logging", Title: "Superuser Logging"},
	}

	sections := buildSections(records)
	if len(sections) != 1 {
		t.Fatalf("expected single top-level 'Services' section, got %d", len(sections))
	}
	services := sections[0]
	if services.Title != "Services" {
		t.Fatalf("expected top title 'Services', got %q", services.Title)
	}
	if len(services.Items) != 0 {
		t.Fatalf("expected no direct items under services, got %d", len(services.Items))
	}
	if len(services.Children) != 2 {
		t.Fatalf("expected feed and logging children under services, got %d", len(services.Children))
	}

	feed := services.Children[0]
	if feed.Title != "Feed" {
		t.Fatalf("expected feed child first, got %q", feed.Title)
	}
	if len(feed.Items) != 1 || feed.Items[0].Slug != "feed-services" {
		t.Fatalf("expected feed-services as a direct item, got %+v", feed.Items)
	}
	if len(feed.Children) != 2 {
		t.Fatalf("expected feed to have download + generate (got %d)", len(feed.Children))
	}

	download := feed.Children[0]
	if download.Title != "Download" {
		t.Fatalf("expected first feed child 'Download', got %q", download.Title)
	}
	if len(download.Items) != 1 || download.Items[0].Title != "Feed Parsing" {
		t.Fatalf("expected feed-parsing under download, got %+v", download.Items)
	}

	logging := services.Children[1]
	if logging.Title != "Logging" {
		t.Fatalf("expected second services child 'Logging', got %q", logging.Title)
	}
	if len(logging.Items) != 1 || logging.Items[0].Title != "Superuser Logging" {
		t.Fatalf("expected superuser-logging under logging, got %+v", logging.Items)
	}
}

func TestRenderSidebarContainsExpectedEntries(t *testing.T) {
	records := []menuRecord{
		{CategoryPath: "platform", Slug: "tour", Title: "Platform Tour"},
		{CategoryPath: "platform/mobile", Slug: "index", Title: "Mobile"},
	}

	sections := buildSections(records)
	sidebar := renderSidebar(sections)

	checks := []string{
		"text: 'Platform'",
		"link: '/platform/tour'",
		"text: 'Mobile'",
		"link: '/platform/mobile/index'",
	}
	for _, expect := range checks {
		if !strings.Contains(sidebar, expect) {
			t.Fatalf("expected sidebar output to contain %q, got %s", expect, sidebar)
		}
	}
}

func TestRenderSidebarRendersDeepHierarchy(t *testing.T) {
	records := []menuRecord{
		{CategoryPath: "services/feed/download", Slug: "feed-parsing", Title: "Feed Parsing"},
	}
	sections := buildSections(records)
	sidebar := renderSidebar(sections)

	checks := []string{
		"text: 'Services'",
		"text: 'Feed'",
		"text: 'Download'",
		"link: '/services/feed/download/feed-parsing'",
	}
	for _, expect := range checks {
		if !strings.Contains(sidebar, expect) {
			t.Fatalf("expected sidebar output to contain %q, got:\n%s", expect, sidebar)
		}
	}
}
