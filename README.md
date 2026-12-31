# lily

`lily` is a lightweight terminal UI for storing and reusing shell commands, prompts, and skill files. It keeps them in one place instead of scattering them across text files, and lets you copy or update them without opening a full editor.

Everything stays on disk as plain text and Markdown, with built-in search, clipboard copy, and in-app editing.

## Controls

### Browsing

| Key | Action |
| --- | --- |
| `↑` / `↓` or `k` / `j` | Select item |
| `Tab` | Switch tabs |
| `PgUp` / `PgDn` or mouse wheel | Scroll preview |
| `/` | Filter items |
| `Enter` | Copy selected item to clipboard |
| `a` | Add new item |
| `e` | Edit selected item |
| `d` | Delete selected item |
| `q` | Quit |

## Storage

`lily` stores all entries locally under `~/.config/lily/`:

- **Commands:** `~/.config/lily/commands/` (one file per item, plain text with a short header)
- **Prompts:** `~/.config/lily/prompts/` (one file per item, plain text or Markdown with a short header)
- **Skills:** `~/.config/lily/skills/<slug>/SKILL.md` (one folder per skill)

You can back up or edit these files directly at any time.

## Build and Run

### Requirements

- Go 1.26.12
- On Linux, `wl-copy` (Wayland) or `xclip` (X11) for native clipboard copy. Without either tool installed, `lily` falls back to OSC 52.

### Build

```bash
git clone https://github.com/JGallardo/lily.git
cd lily
go build -o lily .
```

### Run

```bash
./lily
```

To run `lily` from any directory, move the compiled binary to a folder on your `PATH`, such as `~/.local/bin/`.

## Built With

- Go (1.26.12)
- Bubble Tea v2 (`charm.land/bubbletea/v2`)
- Lip Gloss v2 (`charm.land/lipgloss/v2`)
- Bubbles v2 (`charm.land/bubbles/v2`)

## License

This source code is available under the [MIT License](./LICENSE).
