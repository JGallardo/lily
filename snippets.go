package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// snippet serves every tab; the tabs differ only in data.
type snippet struct {
	title string
	body  string
	path  string
}

// parseSnippets parses the old flat "# Title" format, used only for
// migration and first-run seeds.
func parseSnippets(data string) []snippet {
	var snippets []snippet
	var cur snippet
	flush := func() {
		if cur.title != "" && cur.body != "" {
			cur.body = strings.TrimRight(cur.body, "\n")
			snippets = append(snippets, cur)
		}
	}
	for _, line := range strings.Split(data, "\n") {
		switch {
		case strings.HasPrefix(line, "# "):
			flush()
			cur = snippet{title: strings.TrimPrefix(line, "# ")}
		case line == "":
			// blank lines are just separators
		default:
			cur.body += line + "\n"
		}
	}
	flush()
	return snippets
}

// readSnippets loads each *.md in dir: title from the frontmatter
// name, body after it, free-form.
func readSnippets(dir string) ([]snippet, error) {
	entries, err := os.ReadDir(dir) // sorted by name
	if err != nil {
		return nil, err
	}
	var items []snippet
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		p := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(p)
		if err != nil {
			continue // skip unreadable files
		}
		fallback := strings.TrimSuffix(entry.Name(), ".md")
		title, body := parseItemFile(string(data), fallback)
		items = append(items, snippet{title: title, body: body, path: p})
	}
	return items, nil
}

// writeSnippets writes each item to its own <slug>.md file, for
// seeding and migration.
func writeSnippets(dir string, items []snippet) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	used := map[string]bool{}
	for _, s := range items {
		slug := uniqueSlug(slugify(s.title), used)
		p := filepath.Join(dir, slug+".md")
		if err := os.WriteFile(p, []byte(itemFileContent(s)), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// itemFileContent renders frontmatter plus body; only the file
// boundary separates entries.
func itemFileContent(s snippet) string {
	return "---\nname: " + s.title + "\n---\n\n" + s.body + "\n"
}

// parseItemFile splits an item file into title and body; fallback is
// usually the file name.
func parseItemFile(data, fallback string) (title, body string) {
	lines := strings.Split(data, "\n")
	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		for i := 1; i < len(lines); i++ {
			if strings.TrimSpace(lines[i]) == "---" {
				title = frontmatterValue(data, "name")
				if title == "" {
					title = fallback
				}
				// drop the one blank separator line after the block
				body = strings.TrimRight(strings.TrimPrefix(strings.Join(lines[i+1:], "\n"), "\n"), "\n")
				return title, body
			}
		}
	}
	return fallback, strings.TrimRight(data, "\n")
}

func slugify(title string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(title) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ', r == '-', r == '_':
			b.WriteRune('-')
		}
		// everything else is dropped
	}
	if s := strings.Trim(b.String(), "-"); s != "" {
		return s
	}
	return "item"
}

// uniqueSlug appends -2, -3, ... on collisions so files are never
// overwritten.
func uniqueSlug(base string, used map[string]bool) string {
	slug := base
	for n := 2; used[slug]; n++ {
		slug = fmt.Sprintf("%s-%d", base, n)
	}
	used[slug] = true
	return slug
}

// uniquePath returns a free dir/<slug>.md, checked on disk rather
// than in the loaded list.
func uniquePath(dir, slug string) string {
	for n := 1; ; n++ {
		name := slug + ".md"
		if n > 1 {
			name = fmt.Sprintf("%s-%d.md", slug, n)
		}
		p := filepath.Join(dir, name)
		if _, err := os.Stat(p); err != nil {
			return p // free, or unwritable; the write reports it
		}
	}
}

// uniqueDir returns a free dir/<slug> folder.
func uniqueDir(dir, slug string) string {
	for n := 1; ; n++ {
		name := slug
		if n > 1 {
			name = fmt.Sprintf("%s-%d", slug, n)
		}
		p := filepath.Join(dir, name)
		if _, err := os.Stat(p); err != nil {
			return p
		}
	}
}

// createItemFile writes a new deduped item file and returns its path.
func createItemFile(root, title, body string) (string, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", err
	}
	p := uniquePath(root, slugify(title))
	s := snippet{title: title, body: body, path: p}
	if err := os.WriteFile(p, []byte(itemFileContent(s)), 0o644); err != nil {
		return "", err
	}
	return p, nil
}
