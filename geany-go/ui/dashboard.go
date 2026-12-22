package ui

import (
	"fmt"
	"sort"
	"strings"
)

// DashboardItem is one truthful control on the single unified dashboard
// surface. Every item names a real backend capability (no dead buttons):
// Label uses a clear action verb ("Sort Lines Ascending", not "Process")
// and Tooltip explains what the control does. Frequency ranks how often
// the control is used (higher = more frequent) and Criticality ranks task
// importance (higher = more critical); ordering uses both so primary
// focal zones hold top-value capabilities. Enabled=false marks a
// control the backend currently withholds; DisabledReason must then say
// why and how to enable it, especially for icon-only or secondary-zone
// controls. SectionID pins the item to its owning section.
type DashboardItem struct {
	ID             string
	Label          string
	Tooltip        string
	SectionID      string
	Frequency      int
	Criticality    int
	Enabled        bool
	DisabledReason string
}

// DashboardSection groups related concepts on the one unified page.
// Primary=true places the section in a primary focal zone; Primary=false
// keeps edge/admin controls visible in a secondary zone, never hidden.
type DashboardSection struct {
	ID      string
	Title   string
	Tooltip string
	Primary bool
	Items   []DashboardItem
}

// Dashboard is the single monolithic settings/features page. Fragmented
// per-area popups converge here; it is partitioned only by section, not
// by hidden Simple/Advanced modes.
type Dashboard struct {
	Sections []DashboardSection
}

// ConfigGetter abstracts the Go config backend for dashboard metrics.
// It matches config.Manager.GetString so callers pass the manager with
// no adapter; test fakes implement the same one-method shape.
type ConfigGetter interface {
	GetString(section, key, fallback string) string
}

// DashboardWindow is implemented by frontend windows that bind to the
// shared Dashboard surface (bobgui, bobui, btk). The registry uses it
// to fan one dashboard out to every toolkit, so switching the active
// frontend never forks the visible feature surface.
type DashboardWindow interface {
	Window
	SetDashboard(d *Dashboard)
	Dashboard() *Dashboard
}

// Dashboard returns the registry's shared surface, lazily building the
// default one so reads never hit a nil pointer.
func (r *Registry) Dashboard() *Dashboard {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.dashboard == nil {
		r.dashboard = DefaultDashboard()
	}
	return r.dashboard
}

// SetDashboard replaces the shared surface and pushes it to every
// registered dashboard-aware frontend. A nil dashboard is ignored.
// Frontends whose windows do not implement DashboardWindow, or report
// no window, are skipped without error.
func (r *Registry) SetDashboard(d *Dashboard) {
	if d == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.dashboard = d
	for _, app := range r.frontends {
		r.pushDashboardLocked(app)
	}
}

// pushDashboardLocked hands the shared surface to one frontend's window
// when the window is dashboard-aware. The caller must hold at least the
// read lock; it never calls back into the registry, so holding the
// write lock is safe.
func (r *Registry) pushDashboardLocked(app Application) {
	if app == nil || r.dashboard == nil {
		return
	}
	win := app.MainWindow()
	if win == nil {
		return
	}
	if dw, ok := win.(DashboardWindow); ok {
		dw.SetDashboard(r.dashboard)
	}
}

// DefaultDashboard builds the single unified surface. Sections arrive in
// focal order (primary first, secondary visible last) and items within
// each section arrive pre-sorted by criticality then frequency.
func DefaultDashboard() *Dashboard {
	d := &Dashboard{Sections: []DashboardSection{
		{
			ID:      "edit",
			Title:   "Edit",
			Tooltip: "Line and blank operations on the active document.",
			Primary: true,
			Items: []DashboardItem{
				{ID: "line-sort", Label: "Sort Lines Ascending", Tooltip: "Sorts selected lines A to Z.", SectionID: "edit", Frequency: 90, Criticality: 90, Enabled: true},
				{ID: "line-duplicate", Label: "Duplicate Lines", Tooltip: "Duplicates selected lines below the selection.", SectionID: "edit", Frequency: 85, Criticality: 80, Enabled: true},
				{ID: "line-delete", Label: "Delete Lines", Tooltip: "Deletes selected lines.", SectionID: "edit", Frequency: 80, Criticality: 85, Enabled: true},
				{ID: "blank-trim", Label: "Trim Trailing Blanks", Tooltip: "Removes trailing whitespace on selected lines.", SectionID: "edit", Frequency: 75, Criticality: 70, Enabled: true},
				{ID: "line-join", Label: "Join Lines", Tooltip: "Joins selected lines with a single space.", SectionID: "edit", Frequency: 60, Criticality: 60, Enabled: true},
				{ID: "line-split", Label: "Split Lines", Tooltip: "Splits lines at the caret into two lines.", SectionID: "edit", Frequency: 50, Criticality: 55, Enabled: true},
			},
		},
		{
			ID:      "search",
			Title:   "Search",
			Tooltip: "Find, replace, and mark across the active document.",
			Primary: true,
			Items: []DashboardItem{
				{ID: "find-next", Label: "Find Next", Tooltip: "Jumps to the next match of the current pattern.", SectionID: "search", Frequency: 95, Criticality: 95, Enabled: true},
				{ID: "replace-all", Label: "Replace All", Tooltip: "Replaces every match and reports the count.", SectionID: "search", Frequency: 88, Criticality: 90, Enabled: true},
				{ID: "mark-all", Label: "Mark All Matches", Tooltip: "Lists every match and its lines at once.", SectionID: "search", Frequency: 82, Criticality: 80, Enabled: true},
				{ID: "bookmark-marked", Label: "Bookmark Marked Lines", Tooltip: "Toggles a bookmark on each line holding a match.", SectionID: "search", Frequency: 70, Criticality: 75, Enabled: true},
			},
		},
		{
			ID:      "view",
			Title:   "View",
			Tooltip: "Tabs, scrolling, minimap, and theme for the current window.",
			Primary: true,
			Items: []DashboardItem{
				{ID: "multiline-tabs", Label: "Show Multi-line Tabs", Tooltip: "Wraps the tab bar onto several rows.", SectionID: "view", Frequency: 78, Criticality: 70, Enabled: true},
				{ID: "document-map", Label: "Show Document Map", Tooltip: "Toggles the minimap preview beside the editor.", SectionID: "view", Frequency: 72, Criticality: 65, Enabled: true},
				{ID: "sync-scroll", Label: "Sync Split Scroll", Tooltip: "Scrolls both split views together.", SectionID: "view", Frequency: 55, Criticality: 60, Enabled: true},
				{ID: "style-configurator", Label: "Open Style Configurator", Tooltip: "Edits base styles and per-language overrides.", SectionID: "view", Frequency: 65, Criticality: 75, Enabled: true},
			},
		},
		{
			ID:      "session",
			Title:   "Session",
			Tooltip: "Recent files, copies, and saved window sessions.",
			Primary: true,
			Items: []DashboardItem{
				{ID: "recent-restore", Label: "Restore Recent Closed File", Tooltip: "Reopens the most recently closed file.", SectionID: "session", Frequency: 84, Criticality: 82, Enabled: true},
				{ID: "recent-open-all", Label: "Open All Recent Files", Tooltip: "Reopens every file in recent history.", SectionID: "session", Frequency: 60, Criticality: 68, Enabled: true},
				{ID: "save-copy-as", Label: "Save a Copy As", Tooltip: "Writes a copy elsewhere; the open file keeps its path.", SectionID: "session", Frequency: 62, Criticality: 72, Enabled: true},
				{ID: "session-restore", Label: "Restore Saved Session", Tooltip: "Reopens the saved document set with cursors and theme.", SectionID: "session", Frequency: 68, Criticality: 78, Enabled: true},
			},
		},
		{
			ID:      "tools",
			Title:   "Tools",
			Tooltip: "Diff, hex, plugins, and encoding helpers.",
			Primary: false,
			Items: []DashboardItem{
				{ID: "find-in-files", Label: "Find in Files", Tooltip: "Searches every file under a folder for the pattern.", SectionID: "tools", Frequency: 86, Criticality: 88, Enabled: true},
				{ID: "compare-diff", Label: "Compare Documents", Tooltip: "Shows line differences between two documents.", SectionID: "tools", Frequency: 58, Criticality: 66, Enabled: true},
				{ID: "hex-view", Label: "Open Hex View", Tooltip: "Shows the active document as editable hex bytes.", SectionID: "tools", Frequency: 45, Criticality: 55, Enabled: true},
				{ID: "encoding-detect", Label: "Detect Encoding", Tooltip: "Sniffs BOM and UTF-8 validity to name the encoding.", SectionID: "tools", Frequency: 52, Criticality: 62, Enabled: true},
				{ID: "plugin-list", Label: "List Plugins", Tooltip: "Lists installed plugins and their load order.", SectionID: "tools", Frequency: 48, Criticality: 58, Enabled: true},
			},
		},
		{
			ID:      "settings",
			Title:   "Settings",
			Tooltip: "Configuration values backing this dashboard.",
			Primary: false,
			Items: []DashboardItem{
				{ID: "config-metrics", Label: "Show Config Metrics", Tooltip: "Shows which dashboard controls the config enables.", SectionID: "settings", Frequency: 66, Criticality: 74, Enabled: true},
				{ID: "reset-theme", Label: "Reset Theme to Defaults", Tooltip: "Clears overrides and restores the default theme.", SectionID: "settings", Frequency: 40, Criticality: 50, Enabled: true},
			},
		},
	}}
	d.Sort()
	return d
}

// Sort orders sections (primary focal zones first, stable by title) and
// items within each section (criticality, then frequency, then ID) so
// navigation follows frequency of use and task criticality.
func (d *Dashboard) Sort() {
	sort.SliceStable(d.Sections, func(i, j int) bool {
		if d.Sections[i].Primary != d.Sections[j].Primary {
			return d.Sections[i].Primary && !d.Sections[j].Primary
		}
		return d.Sections[i].Title < d.Sections[j].Title
	})
	for i := range d.Sections {
		items := d.Sections[i].Items
		sort.SliceStable(items, func(a, b int) bool {
			if items[a].Criticality != items[b].Criticality {
				return items[a].Criticality > items[b].Criticality
			}
			if items[a].Frequency != items[b].Frequency {
				return items[a].Frequency > items[b].Frequency
			}
			return items[a].ID < items[b].ID
		})
	}
}

// OrderedSections returns a copy in display order; mutating the result
// never disturbs the dashboard.
func (d *Dashboard) OrderedSections() []DashboardSection {
	if d == nil {
		return nil
	}
	out := make([]DashboardSection, len(d.Sections))
	for i, sec := range d.Sections {
		cp := sec
		cp.Items = append([]DashboardItem(nil), sec.Items...)
		out[i] = cp
	}
	return out
}

// FindItem locates one control by ID across every section.
func (d *Dashboard) FindItem(id string) (DashboardItem, bool) {
	if d == nil {
		return DashboardItem{}, false
	}
	for _, sec := range d.Sections {
		for _, it := range sec.Items {
			if it.ID == id {
				return it, true
			}
		}
	}
	return DashboardItem{}, false
}

// Validate proves the surface has no dead controls: exactly one unified
// page of sections, unique item IDs, every item labeled with a tooltip,
// every item pinned to a real section, and every disabled item explaining
// why and how to enable it.
func (d *Dashboard) Validate() error {
	if d == nil {
		return fmt.Errorf("dashboard is nil")
	}
	if len(d.Sections) == 0 {
		return fmt.Errorf("dashboard has no sections")
	}
	sectionIDs := make(map[string]bool, len(d.Sections))
	for _, sec := range d.Sections {
		if strings.TrimSpace(sec.ID) == "" {
			return fmt.Errorf("section with empty ID")
		}
		if strings.TrimSpace(sec.Title) == "" {
			return fmt.Errorf("section %q has empty title", sec.ID)
		}
		if len(sec.Items) == 0 {
			return fmt.Errorf("section %q has no items", sec.ID)
		}
		sectionIDs[sec.ID] = true
	}
	seen := make(map[string]bool)
	for _, sec := range d.Sections {
		for _, it := range sec.Items {
			if strings.TrimSpace(it.ID) == "" {
				return fmt.Errorf("item with empty ID in section %q", sec.ID)
			}
			if seen[it.ID] {
				return fmt.Errorf("duplicate item ID %q", it.ID)
			}
			seen[it.ID] = true
			if strings.TrimSpace(it.Label) == "" {
				return fmt.Errorf("item %q has empty label", it.ID)
			}
			if strings.TrimSpace(it.Tooltip) == "" {
				return fmt.Errorf("item %q has empty tooltip", it.ID)
			}
			if !sectionIDs[it.SectionID] {
				return fmt.Errorf("item %q pins unknown section %q", it.ID, it.SectionID)
			}
			if !it.Enabled && strings.TrimSpace(it.DisabledReason) == "" {
				return fmt.Errorf("item %q is disabled without a reason", it.ID)
			}
		}
	}
	return nil
}

// ApplyConfigMetrics connects Go backend config values to the dashboard.
// A nil getter leaves the surface untouched. For each item it reads
// GetString("dashboard", itemID, "enabled"): values "disabled", "off",
// "0", or "false" (case-insensitive, trimmed) withhold the control with
// a reason naming the exact key to re-enable; anything else (including
// missing keys) leaves the control enabled. It reports how many controls
// the config withheld.
func (d *Dashboard) ApplyConfigMetrics(getter ConfigGetter) int {
	if d == nil || getter == nil {
		return 0
	}
	withheld := 0
	for si := range d.Sections {
		for ii := range d.Sections[si].Items {
			it := &d.Sections[si].Items[ii]
			raw := getter.GetString("dashboard", it.ID, "enabled")
			switch strings.ToLower(strings.TrimSpace(raw)) {
			case "disabled", "off", "0", "false":
				it.Enabled = false
				it.DisabledReason = fmt.Sprintf("Withheld by config [dashboard] %s; set it to enabled.", it.ID)
				withheld++
			default:
				it.Enabled = true
				it.DisabledReason = ""
			}
		}
	}
	return withheld
}
