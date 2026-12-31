package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func skillsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "lily", "skills"), nil
}

// loadSkills reads each <slug>/SKILL.md: title from the first
// heading, body the whole file.
func loadSkills() ([]snippet, error) {
	dir, err := skillsPath()
	if err != nil {
		return nil, err
	}

	// Seed only when the directory is missing; user edits are never
	// re-seeded.
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		if err := seedSkills(dir); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(dir) // sorted by name
	if err != nil {
		return nil, err
	}
	var skills []snippet
	for _, entry := range entries {
		if !entry.IsDir() {
			continue // skills are folders, not loose files
		}
		slug := entry.Name()
		data, err := os.ReadFile(filepath.Join(dir, slug, "SKILL.md"))
		if err != nil {
			continue // a folder without SKILL.md isn't a skill
		}
		skills = append(skills, snippet{
			title: skillTitle(string(data), slug),
			body:  string(data),
			path:  filepath.Join(dir, slug, "SKILL.md"),
		})
	}
	return skills, nil
}

// createSkillDir writes a new <slug>/SKILL.md, generating the
// frontmatter and heading from the title.
func createSkillDir(root, title, body string) (string, error) {
	dir := uniqueDir(root, slugify(title))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	slug := filepath.Base(dir) // the deduped folder name is the name
	content := "---\n" +
		"name: " + slug + "\n" +
		"description: \"TODO: describe when to use this skill.\"\n" +
		"license: MIT\n" +
		"---\n\n" +
		"# " + title + "\n\n" +
		body + "\n"
	p := filepath.Join(dir, "SKILL.md")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		return "", err
	}
	return p, nil
}

// skillTitle: first # heading, else frontmatter name, else the slug.
func skillTitle(body, slug string) string {
	for _, line := range strings.Split(body, "\n") {
		if t := strings.TrimSpace(line); strings.HasPrefix(t, "# ") {
			return strings.TrimPrefix(t, "# ")
		}
	}
	if n := frontmatterValue(body, "name"); n != "" {
		return n
	}
	return slug
}

// frontmatterValue reads a top-level key from the --- block; line
// matching suffices for flat values.
func frontmatterValue(body, key string) string {
	lines := strings.Split(body, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return "" // no frontmatter
	}
	for _, line := range lines[1:] {
		if strings.TrimSpace(line) == "---" {
			break // end of frontmatter
		}
		if strings.HasPrefix(line, key+":") {
			v := strings.TrimSpace(strings.TrimPrefix(line, key+":"))
			return strings.Trim(v, `"`)
		}
	}
	return ""
}

// seedSkills writes the starter skills, one folder each.
func seedSkills(dir string) error {
	seeds := map[string]string{
		"explain-diff-first": `---
name: explain-diff-first
description: "Say what a change does and why before showing the code."
license: MIT
---

# Explain the diff first

- One or two plain-English lines before any code: what changes, why.
- Flag risky changes and what to watch for after applying them.
`,
		"debug-in-small-steps": `---
name: debug-in-small-steps
description: "Narrow bugs down with one small change or check at a time."
license: MIT
---

# Debug in small steps

- Change one thing, run, observe. Never two changes at once.
- Form a guess first, then design the smallest check that can disprove it.
`,
		"no-unasked-refactors": `---
name: no-unasked-refactors
description: "Never rename, reformat, or refactor code unasked."
license: MIT
---

# No unasked-for refactors

- Answer simple questions in words. Touch code only when asked.
- New ideas get proposed, not applied.
`,
		"verify-in-real-terminal": `---
name: verify-in-real-terminal
description: "Build and run the real thing before claiming it works."
license: MIT
---

# Verify in the real terminal

- Claims of "it works" need a command and its real output behind them.
- Build, vet, run — then report what actually happened.
`,
	}
	for slug, body := range seeds {
		p := filepath.Join(dir, slug)
		if err := os.MkdirAll(p, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(p, "SKILL.md"), []byte(body), 0o644); err != nil {
			return err
		}
	}
	return nil
}
