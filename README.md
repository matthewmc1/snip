# snip - Weekly Team Snippet Manager

A TUI-based CLI tool for managing weekly team snippets and generating newsletters. Inspired by k9s.

## Features

- 📝 **Interactive TUI** for managing snippets (like k9s)
- 🏷️ **Four categories**: Outcomes, Code Changes, Project Work, Blockers
- 📧 **Email generation** for weekly newsletters with export preview
- 💾 **JSON storage** with weekly files (Sunday-Saturday weeks)
- 👥 **Multi-user support** with author tracking
- 📦 **Export history** with automatic archiving
- 🗂️ **Week tracking** with rolling weekly snapshots

## Installation

```bash
go build -o snip
# Optional: move to PATH
sudo mv snip /usr/local/bin/
```

## Usage

### Launch TUI (Interactive Mode)

```bash
snip tui
```

**TUI Controls:**
- `a` - Add new snippet
- `d` - Delete selected snippet
- `e` - Export preview (shows email, press `s` to save)
- `r` - Refresh view
- `q` - Quit
- `↑/↓` - Navigate list

**Export View:**
- `s` - Save export to file and mark as exported
- `↑/↓` - Scroll through preview
- `q/esc` - Back to list

### CLI Commands

**Add a snippet:**
```bash
snip add outcomes "Completed user authentication feature"
snip add code "Refactored API endpoints for better performance"
snip add project "Sprint planning for Q4 roadmap"
snip add blockers "Waiting on design approval for dashboard"
```

**Export as email:**
```bash
snip export              # Display email output
snip export --save       # Save to file and mark as exported
snip export -s           # Short form
```

**View history:**
```bash
snip history             # List all weeks and export status
```

## Data Storage

Snippets are stored in `~/.snip/` with the following structure:

```
~/.snip/
├── 2025-W40.json          # Current/active week data
├── 2025-W39.json          # Previous week data
├── archive/               # Archived weeks (optional)
│   └── 2025-W38.json
└── exports/               # Exported emails
    ├── 2025-W40.txt
    └── 2025-W39.txt
```

**Week Files:**
- Format: `YYYY-WWW.json` (e.g., `2025-W40.json`)
- Weeks run **Sunday to Saturday**
- Includes timestamp, author, export status
- Automatically creates new file when week changes

**Exports:**
- Saved as `.txt` files in `exports/` directory
- Week marked as "exported" after saving
- History preserved for reference

## Email Output Format

```
Subject: Weekly Team Update - W40 2025

# Weekly Team Update
Week W40, 2025

## 🎯 Outcomes Progressed This Week
- Completed user authentication feature [user1]
- ...

## 💻 Code Changes
- Refactored API endpoints [user2]
- ...

## 📋 Project Work
- Sprint planning for Q4 [user3]
- ...

## 🚧 Blockers & Issues
- Waiting on design approval [user4]
- ...
```

## Configuration

Create `~/.snip.yaml` to customize:

```yaml
data_dir: /path/to/snippets  # Default: ~/.snip
```

## Tech Stack

- **Go** - Core language
- **Cobra** - CLI framework
- **Viper** - Configuration
- **Bubble Tea** - TUI framework
- **Lipgloss** - Styling

## Workflow

### Weekly Cycle (Sunday-Saturday)

1. **Throughout the week:**
   - Team members run `snip tui` or `snip add [category] "[text]"`
   - Add snippets as work progresses
   - Review entries with `snip tui`

2. **End of week (Saturday):**
   - Run `snip tui` and press `e` for export preview
   - Review the generated email
   - Press `s` to save export (marks week as exported)
   - OR: Run `snip export --save` from CLI

3. **Share with team:**
   - Copy from preview, or
   - Open `~/.snip/exports/YYYY-Www.txt`
   - Paste into email/Slack/Teams

4. **Next week (Sunday):**
   - Automatically creates new week file
   - Previous week's data preserved
   - View history with `snip history`

### Team Collaboration

- Each team member maintains their own `~/.snip/` directory
- Use shared Git repo or network drive for team-wide snippets
- Author name automatically added to entries
- Export combines all entries for weekly newsletter
