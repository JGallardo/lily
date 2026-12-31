package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func promptsDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "lily", "prompts"), nil
}

// oldPromptsPath is the legacy flat file, read once for migration
// and left in place as a backup.
func oldPromptsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "lily", "prompts.txt"), nil
}

// seedPromptsTXT is the first-run content in the old flat format.
const seedPromptsTXT = `# No unasked-for edits
Do not refactor, rename, or reformat anything I did not ask about. For simple questions, answer in words only — no code changes unless I explicitly request them.

# Explain each change
Before showing a diff, state in one or two plain-English lines what the change does and why it is needed.

# Keep output short
Never print more than 20 lines of command output. Summarize anything longer instead of dumping it.

# One step at a time
Do one small step, then stop and wait for my confirmation before continuing.
`

// loadPrompts reads the folder, migrating the old file or seeding
// starters on first run only.
func loadPrompts() ([]snippet, error) {
	dir, err := promptsDir()
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		items := parseSnippets(seedPromptsTXT)
		if old, err := oldPromptsPath(); err == nil {
			if data, err := os.ReadFile(old); err == nil {
				if got := parseSnippets(string(data)); len(got) > 0 {
					items = got // the old file stays as a backup
				}
			}
		}
		if err := writeSnippets(dir, items); err != nil {
			return nil, err
		}
	}
	return readSnippets(dir)
}
