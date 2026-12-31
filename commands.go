package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func commandsDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "lily", "commands"), nil
}

// oldCommandsPath is the legacy flat file, read once for migration
// and left in place as a backup.
func oldCommandsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "lily", "commands.txt"), nil
}

// seedCommandsTXT is the first-run content in the old flat format.
const seedCommandsTXT = `# Drive type and usage
lsblk -o NAME,TYPE,SIZE,FSTYPE,MOUNTPOINT

# RAM in use
free -h

# Who is listening on which port
sudo ss -tulpn

# Git: prune deleted remote branches
git fetch --prune

# Biggest files under the current directory
du -ah . | sort -rh | head -20
`

// loadCommands reads the folder, migrating the old file or seeding
// starters on first run only.
func loadCommands() ([]snippet, error) {
	dir, err := commandsDir()
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		items := parseSnippets(seedCommandsTXT)
		if old, err := oldCommandsPath(); err == nil {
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
