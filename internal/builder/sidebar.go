package builder

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// sidebarNode is a tree node used to assemble VitePress sidebar groups from
// records whose CategoryPath may have arbitrary depth (e.g. "a/b/c/d").
type sidebarNode struct {
	Key      string
	Title    string
	Items    []menuRecord
	Children []*sidebarNode
	childMap map[string]*sidebarNode
}

func newSidebarNode(key, title string) *sidebarNode {
	return &sidebarNode{
		Key:      key,
		Title:    title,
		Items:    nil,
		Children: nil,
		childMap: map[string]*sidebarNode{},
	}
}

func (n *sidebarNode) child(key string) *sidebarNode {
	if existing, ok := n.childMap[key]; ok {
		return existing
	}
	node := newSidebarNode(key, formatTitle(key))
	n.childMap[key] = node
	n.Children = append(n.Children, node)
	return node
}

func (b *Builder) generateConfig(env environment, records []menuRecord) error {
	if b.cfg.Verbose {
		fmt.Println("[4/7] Generating VitePress sidebar configuration")
	}

	roots := buildSections(records)
	sidebar := renderSidebar(roots)

	baseData, err := os.ReadFile(env.baseConfig)
	if err != nil {
		return fmt.Errorf("failed to read base config %s: %w", env.baseConfig, err)
	}

	const placeholder = "// SIDEBAR_ITEMS - will be replaced by build script"
	var output []byte

	baseString := string(baseData)
	if strings.Contains(baseString, placeholder) {
		output = []byte(strings.Replace(baseString, placeholder, sidebar, 1))
	} else if len(roots) > 0 {
		return fmt.Errorf("placeholder '%s' not found in %s", placeholder, env.baseConfig)
	} else {
		output = baseData
	}

	tempConfig := filepath.Join(env.tempDir, ".vitepress", "config.js")
	if err := os.MkdirAll(filepath.Dir(tempConfig), 0o755); err != nil {
		return fmt.Errorf("failed to create temp config directory: %w", err)
	}
	if err := os.WriteFile(tempConfig, output, 0o644); err != nil {
		return fmt.Errorf("failed to write %s: %w", tempConfig, err)
	}
	if err := os.WriteFile(env.outputConfig, output, 0o644); err != nil {
		return fmt.Errorf("failed to write %s: %w", env.outputConfig, err)
	}

	return nil
}

// buildSections groups records into a tree structure based on their slash-
// separated CategoryPath. Each segment of the path becomes a sidebar group.
// Top-level segments are returned as sidebar sections; the General bucket is
// used for records without a category.
func buildSections(records []menuRecord) []*sidebarNode {
	root := newSidebarNode("", "")

	for _, rec := range records {
		category := normalizeCategoryPath(rec.CategoryPath)
		if category == "" {
			general := root.child("")
			general.Title = "General"
			general.Items = append(general.Items, rec)
			continue
		}

		parts := strings.Split(category, "/")
		node := root
		for _, part := range parts {
			node = node.child(part)
		}
		node.Items = append(node.Items, rec)
	}

	finalize(root)

	// Stable ordering: by key (case-insensitive); items already sorted via
	// finalize. The "General" bucket (empty key) sorts before others.
	sort.SliceStable(root.Children, func(i, j int) bool {
		return strings.ToLower(root.Children[i].Key) < strings.ToLower(root.Children[j].Key)
	})

	return root.Children
}

// finalize sorts the items and children of each node in the tree.
func finalize(node *sidebarNode) {
	sortMenuRecords(node.Items)
	sort.SliceStable(node.Children, func(i, j int) bool {
		return strings.ToLower(node.Children[i].Key) < strings.ToLower(node.Children[j].Key)
	})
	for _, child := range node.Children {
		finalize(child)
	}
}

func sortMenuRecords(items []menuRecord) {
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Slug == "index" && items[j].Slug != "index" {
			return true
		}
		if items[i].Slug != "index" && items[j].Slug == "index" {
			return false
		}
		return strings.ToLower(items[i].Title) < strings.ToLower(items[j].Title)
	})
}

// renderSidebar emits a VitePress sidebar JS fragment. Each top-level node is
// rendered with 6-space indentation (matching the placeholder context inside
// base.config.js). Nested children are indented relative to their parent.
func renderSidebar(roots []*sidebarNode) string {
	if len(roots) == 0 {
		return ""
	}

	const topIndent = 6
	var lines []string
	for _, root := range roots {
		lines = append(lines, renderSidebarNode(root, topIndent)...)
	}
	return strings.Join(lines, "\n")
}

func renderSidebarNode(node *sidebarNode, indent int) []string {
	sp := strings.Repeat(" ", indent)
	innerSp := strings.Repeat(" ", indent+2)
	itemSp := strings.Repeat(" ", indent+4)

	var lines []string
	lines = append(lines, fmt.Sprintf("%s{", sp))
	lines = append(lines, fmt.Sprintf("%stext: '%s',", innerSp, escapeQuotes(node.Title)))
	lines = append(lines, fmt.Sprintf("%scollapsed: true,", innerSp))
	lines = append(lines, fmt.Sprintf("%sitems: [", innerSp))

	for _, item := range node.Items {
		lines = append(lines, renderSidebarItem(item, itemSp))
	}
	for _, child := range node.Children {
		lines = append(lines, renderSidebarNode(child, indent+4)...)
	}

	lines = append(lines, fmt.Sprintf("%s]", innerSp))
	lines = append(lines, fmt.Sprintf("%s},", sp))
	return lines
}

func renderSidebarItem(item menuRecord, indent string) string {
	linkParts := []string{item.CategoryPath, item.Slug}
	link := strings.Trim(strings.Join(linkParts, "/"), "/")
	return fmt.Sprintf("%s{ text: '%s', link: '/%s' },", indent, escapeQuotes(item.Title), link)
}
