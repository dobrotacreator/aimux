# TUI Redesign — Design Spec

## Overview

Full visual redesign of the aimux TUI: modern minimalist style (like Claude Code CLI / gh-dash), Rose Quartz color palette, animations, smart inputs, adaptive layout.

## Design System

### Color Palette

| Role | Hex | ANSI 256 | Usage |
|------|-----|----------|-------|
| primary | #f9a8d4 | 218 | Active tab, selection, accents |
| primary-dim | #d4789c | 175 | Hover, secondary pink |
| accent | #818cf8 | 141 | Secondary accent, gradient endpoints, tags |
| bg-base | #121218 | 234 | Main background |
| bg-raised | #1c1c24 | 236 | Raised panels, status bar |
| bg-detail | #16161e | 235 | Detail cards, modals |
| border | #2a2a35 | 237 | Borders, separators |
| text-primary | #e4e4e7 | 254 | Main text |
| text-secondary | #a1a1aa | 248 | Secondary text |
| text-muted | #71717a | 243 | Muted text, hints |
| text-dim | #52525b | 240 | Dimmest text |
| success | #34d399 | 79 | Active, done, completed |
| warning | #fbbf24 | 220 | Waiting, medium priority |
| error | #f87171 | 210 | Errors, high priority |
| info | #38bdf8 | 117 | Executing, info messages |

### Icons (Unicode)

- Session states: `⠋` active (animated braille spinner), `●` waiting, `◆` executing, `○` stopped
- Tasks: `✓` done, `▸` in_progress, `○` pending
- Priorities: `▲` high, `■` medium, `▽` low
- UI: `◈` logo, `·` separator, `⏱` timer

### Typography

- Column headers: UPPERCASE, letter-spacing, text-dim color
- Selected row: text-primary (brighter than rest)
- Tab counts: accent color, adjacent to tab name

## Global Chrome

### Header Bar

Single line at the top:
```
◈ aimux │ ● 2 ● 1 ○ 1                              ⏱ uptime 1h24m
```
- Logo `◈ aimux` in primary color
- Session state counters: colored dots with counts (success/warning/dim)
- Uptime timer on the right (updates every second)
- Hides summary counters at width <80, hides uptime at width <90

### Tab Bar — Browser Tabs

Active tab visually merges into the content panel border:
```
┌─Sessions 4─┐
│             │ TODO 7    Projects 3
│  content    └──────────────────────
│  panel ...
└────────────────────────────────────
```
- Active tab: primary color text, bold, bg-raised background, border connects to content panel (border-bottom removed)
- Inactive tabs: text-muted color, sit on the border line
- Tab counts: accent color number next to name (hidden at width <90)

### Content Panel

- Bordered with `border` color, rounded corners (where lipgloss supports)
- Active tab's border-bottom merges with panel border-top
- All content renders inside this panel

### Status Bar — Pill

Below the content panel:
```
┌─────────────────────────────────────────────────────────┐
│ ↑↓ navigate · ⏎ attach · r refresh              ? help │
└─────────────────────────────────────────────────────────┘
```
- bg-raised background, rounded corners
- Left: contextual hints for current mode (dynamic)
- Right: `? help` in primary color
- Hints change per tab and per input mode

### Row Selection

- Left border: 2px solid primary
- Background: gradient from `rgba(primary, 0.15)` fading to transparent (left to right)
- Text: text-primary (brighter than unselected rows)

## Sessions Tab

### Table Columns

PROJECT | SESSION | STATE | TASKS | LAST ACTION

- State: colored icon + colored text (success=active, warning=waiting, info=executing, dim=stopped)
- Tasks: inline mini-bars — colored blocks showing done/in_progress/pending proportions + "N/M" count
- Proportional widths: 18% | 16% | 18% | 16% | remaining

### Detail Panel (Bottom)

Raised card (bg-detail + subtle border) below the session list:
```
┌──────────────────────────────────────────────────┐
│ myapp / main-1                    ⠋ active · ⏱ 12m34s │
│                                                        │
│ Progress  ████████░░░░░░░░░░░  2/5 done                │
│                                                        │
│ ✓ setup development environment                        │
│ ✓ parse CLI arguments                                  │
│ ▸ write request handler — in progress                  │
│ ○ add unit tests                                       │
│ ○ write documentation                                  │
└────────────────────────────────────────────────────────┘
```
- Header: session name in primary + state icon + timer
- Progress bar: pink→indigo gradient fill on border track
- Task list: status icons (✓/▸/○), current task in text-primary, pending in text-dim
- Adaptive height: shows full list at ≥30 rows, truncates at 20-29, hidden at <20

### States

- **Normal**: table + detail panel
- **Empty**: centered `○` icon + "No active sessions" + hint to go to Projects tab
- **Loading**: animated spinner in header + centered "Loading sessions..."

## TODO Tab

### Table Columns

PRI | STATUS | TEXT | PROJECT | TAGS

- Priority: colored icons — `▲` high (error), `■` medium (warning), `▽` low (success)
- Status: bracketed — `[todo]` (muted), `[in_progress]` (info), `[done]` (success)
- Tags: accent color, `#` prefix
- Proportional widths: 6% | 14% | 36% | 14% | remaining

### Filter Indicator

Above the table, single line:
```
Filter: all                                    7 items
Filter: todo, in_progress · #auth             1 result
```

### Cascading Filter (f key)

Two-level filter system:

**Level 1 — Category selection:**
Raised card (bg-detail) with list:
```
┌──────────────────────────────────────┐
│ FILTER BY                            │
│ ▸ Status       todo, in_progress, done│
│   Priority     high, medium, low     │
│   Tags         6 tags                │
│   ✕ Clear all filters                │
└──────────────────────────────────────┘
```
- Standard list navigation (↑↓ + Enter)
- Each category shows value preview on the right in text-dim
- "Clear all" in error color at bottom
- List behind is dimmed

**Level 2 — Value toggles:**
Raised card with breadcrumb:
```
┌──────────────────────────────────────┐
│ FILTER BY › STATUS                   │
│ ● todo                               │
│ ● in_progress                        │
│ ○ done                               │
└──────────────────────────────────────┘
```
- Breadcrumb: `FILTER BY › CATEGORY` with category in primary (or accent for tags)
- Space toggles ●/○
- List below updates live as filters change
- Enter applies and returns to list, Esc goes back to level 1
- Tags level uses accent (indigo) color for active items

### Input Mode (Add / Edit)

Raised card with labeled fields:
```
┌──────────────────────────────────────┐
│ NEW TODO                             │
│ Text     [Implement websocket han│]  │
│ Tags     comma-separated tags...     │
└──────────────────────────────────────┘
```
- Title: "NEW TODO" or "EDIT TODO" in primary, UPPERCASE, letter-spacing
- Active field: visible cursor, editable
- Inactive field: dimmed placeholder
- Step indicator in status bar: "step 1/2"
- List behind dimmed for context
- Same card pattern for search mode (single field)

## Projects Tab

### Table Columns

NAME | TYPE | CONTAINER | WORK DIR | STATUS DIR

- Type: color-coded — `docker` in info blue, `local` in success green
- Container: `—` for local projects

### Add Form — Smart Inputs

Raised card with 5 fields:

| Field | Input Type | Behavior |
|-------|-----------|----------|
| Name | Free text | No assistance |
| Type | Toggle selector | `docker` ↔ `local`. Space/←→ to switch. Active option: primary text + subtle rgba tint. Inactive: text-dim. Changes other field defaults, hides Container for local |
| Container | Autocomplete dropdown | Fetches running containers via `docker ps`. Type to fuzzy-filter list. ↑↓ navigate, Enter select. Shows container status (running/stopped). Hidden when type=local |
| Work Dir | Text with default | Default: `/workspace` (docker) or `~/` (local). Shown dimmed with "(default)" hint. Editable |
| Status Dir | Text with default | Default from `DefaultStatusDir`. Shown dimmed with "(default)" hint. Rarely needs editing |

Active field indicator: `▸` prefix in primary + primary border on input.
Field counter in status bar: "field 1/5".

### Delete Confirmation

Raised card with error-tinted border:
```
┌──────────────────────────────────────┐
│ Delete project "myapp"?              │
│ This will not remove the container.  │
│ Press y to confirm · n / esc cancel  │
└──────────────────────────────────────┘
```
- Border: `rgba(error, 0.3)`
- Deleted item highlighted with error left border in dimmed list
- Status bar shows confirm controls in error color

### Setup Prompt

Raised card with success-tinted border (after project creation):
```
┌──────────────────────────────────────┐
│ ✓ Project "my-service" created       │
│ Run setup to install hooks?          │
│ Press y to setup · n to skip         │
└──────────────────────────────────────┘
```
- Border: `rgba(success, 0.3)`
- New project highlighted with success left border

## Animations & Dynamic Effects

### Tick Engine

Single `tea.Tick` at 80ms interval drives all fast animations. Separate 1s tick for timers.

### Braille Spinner

Sequence: `⠋ ⠙ ⠹ ⠸ ⠼ ⠴ ⠦ ⠧ ⠇ ⠏` cycling every 80ms.
Shown for `active` state sessions in:
- Table state column
- Detail panel header

### Color Transitions

When session state changes (e.g., active → waiting):
- Interpolate between source and target ANSI colors over 3-4 frames (~300ms)
- Applies to state icon and state text color

### Pulse Animation

Attract attention to new/changed elements:
- New session appears: row text toggles between text-primary and primary 3 times (~1.5s)
- Error in status bar: text pulses error color 2 times
- Then stabilizes to normal state

### Gradient Progress Bar

Fill gradient: primary (#f9a8d4) → accent (#818cf8) left to right.
On progress change: smooth width expansion over ~200ms (several intermediate widths via tick).

### Fade-in on Data Refresh

New data appears with brightness transition: text-dim → text-secondary over 3 frames.
Only triggers when data actually changed (not on every 3s poll cycle).

### Timers

- Detail panel: `⏱ 12m34s` session duration, updates every 1s
- Header bar: overall app uptime

## Help — Floating Panel

Non-blocking panel in bottom-right corner. Content remains fully interactive.

### Behavior

- `?` toggles open/close
- All other keybindings continue to work while help is open
- Panel adapts content to current tab (contextual shortcuts)
- Updates when switching tabs

### Layout

Fixed width ~28 characters, positioned bottom-right over content:
```
                              ┌─────────────────────┐
                              │ Shortcuts    Sessions│
                              │ NAVIGATION           │
                              │ ↑↓ jk   navigate     │
                              │ Tab     switch tab    │
                              │ ⏎       attach        │
                              │ ACTIONS              │
                              │ r       refresh       │
                              │ GENERAL              │
                              │ ?       close help    │
                              │ q       quit          │
                              └─────────────────────┘
```
- bg-detail background with border and shadow (box-shadow via lipgloss if possible, or border only)
- Keys in primary color, descriptions in text-secondary
- Category headers in text-dim, UPPERCASE, letter-spacing
- Header: "Shortcuts" in primary bold + tab name in text-dim
- Width narrows to ~20 chars at terminal width <80

## Responsive Behavior

### Width Breakpoints

| Width | Behavior |
|-------|----------|
| ≥120 cols | Full layout: all table columns, detail panel, floating help |
| 80-119 cols | Medium: hide least important columns (Status Dir in Projects, Tags in TODO if overflow). Detail panel truncates task list |
| <80 cols | Minimal: key columns only (Name+State for Sessions, Priority+Status+Text for TODO). Detail panel: progress bar + count only. Help panel ~20 chars wide |

### Height Breakpoints

| Height | Behavior |
|--------|----------|
| ≥30 rows | Full: header + tabs + content + detail panel + status bar |
| 20-29 rows | Detail panel reduced: progress bar + 2-3 tasks max |
| <20 rows | Detail panel hidden. Header stays single-line |

### Principles

- Columns hide right-to-left (least important first)
- Never hide: name, state, primary action column
- Content panel border always present (structure preserved)
- Tab counts hidden at width <90
- Header summary hidden at width <80

## Visual Patterns (Consistent Across Tabs)

| Pattern | Usage |
|---------|-------|
| Raised card | Filter menus, input forms, detail panels, confirmations, help |
| Gradient row selection | Selected row in all list views |
| Left border accent | Selected items, current filter category |
| Dimmed background list | Behind modal cards during input/filter/confirm modes |
| Contextual status bar | Hints change per mode, controls on left, help toggle on right |
| Step/field counter | Multi-step inputs show progress in status bar |
| Breadcrumb navigation | Cascading filter: `FILTER BY › STATUS` |
| Color-tinted borders | Semantic context: error=red, success=green, normal=border |
