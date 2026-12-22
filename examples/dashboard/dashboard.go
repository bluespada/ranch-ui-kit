package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch-ui-kit"
	"github.com/bluespada/ranch-ui-kit/components"
	"github.com/bluespada/ranch-ui-kit/components/chart"
	styleattr "github.com/bluespada/ranch/pkg/style"
)

const (
	pageIssues      = 0
	pagePerformance = 1
	pageReleases    = 2

	// issuePageSize is the rows the Issues table shows per page.
	issuePageSize = 4

	// sidebarWidth is the default width of the sidebar pane.
	sidebarWidth = 20
	// sidebarMin and sidebarMax bound the resizable sidebar.
	sidebarMin = 16
	sidebarMax = 36
	// sidebarBreakpoint is the width at which the sidebar sits beside the page
	// instead of collapsing into a top navigation row.
	sidebarBreakpoint = 86
)

// navItem is one entry of the sidebar navigation.
type navItem struct {
	Label string
	Glyph string
}

// navItems are the pages in display order.
var navItems = [...]navItem{
	{Label: "Issues", Glyph: "◉"},
	{Label: "Performance", Glyph: "◷"},
	{Label: "Releases", Glyph: "⚑"},
}

// dashboard is the senter page pushed after a successful sign in.
type dashboard struct {
	app    *App
	focus  *ranch.Focus
	scroll *ranch.Store[int]
}

// newDashboard builds the dashboard route for app.
func newDashboard(app *App) *dashboard {
	return &dashboard{
		app:    app,
		focus:  ranch.NewFocus("nav", "range", "table"),
		scroll: ranch.NewStore(0),
	}
}

// OnKey implements ranch.KeyHandler: Tab moves focus, Up and Down move the
// page or the selected issue, Enter opens the issue dialog, r refreshes, t
// cycles themes, l signs out, and q quits.
func (d *dashboard) OnKey(key ranch.Key) bool {
	if key.Mods != 0 || key.Kind == ranch.KeyRelease {
		return false
	}
	if d.app.state.Get().DialogOpen {
		return false
	}
	if d.focus.HandleKey(key) {
		return true
	}
	switch key.Code {
	case ranch.KeyUp:
		switch d.focus.Active() {
		case "nav":
			d.selectPage(-1)
			return true
		}
	case ranch.KeyDown:
		switch d.focus.Active() {
		case "nav":
			d.selectPage(1)
			return true
		}
	case ranch.KeyEnter:
		if d.focus.Active() == "table" {
			d.openIssueDialog()
			return true
		}
	case 'r':
		d.refresh()
		return true
	case 't':
		d.cycleTheme()
		return true
	case 'l':
		d.app.update(func(s *State) {
			s.Password = ""
			s.Error = ""
		})
		ranch.Pop(nil)
		return true
	case ranch.KeyQ:
		ranch.Quit()
		return true
	}
	return false
}

// selectPage moves the active page by delta within the navigation items.
func (d *dashboard) selectPage(delta int) {
	tab := min(max(d.app.state.Get().Tab+delta, 0), len(navItems)-1)
	d.selectTab(tab)
}

// selectTab shows the page at index and scrolls it to the top.
func (d *dashboard) selectTab(index int) {
	d.app.update(func(s *State) { s.Tab = index })
	d.scroll.Set(0)
}

// refresh bumps the refresh counter and reports it in a toast.
func (d *dashboard) refresh() {
	count := 0
	d.app.update(func(s *State) {
		s.Refreshed++
		count = s.Refreshed
	})
	d.app.toast(fmt.Sprintf("Refreshed %d time(s)", count), "↻", d.app.colors.Info, 0)
}

// cycleTheme moves to the next theme and hands it to MaterialKit.
func (d *dashboard) cycleTheme() {
	d.app.theme.Update(func(index *int) { *index = (*index + 1) % len(d.app.names) })
	name := d.app.names[d.app.theme.Get()]
	uikit.SetTheme(name)
	d.app.toast("Theme: "+name, "●", d.app.colors.Info, 2*time.Second)
}

// openIssueDialog opens the detail dialog for the selected issue.
func (d *dashboard) openIssueDialog() {
	state := d.app.state.Get()
	colors := d.app.colors
	style := colors.StreamStyle()
	table := components.DataTable[issue]{
		Columns:    issueColumns(colors, style),
		Rows:       issues,
		SortColumn: state.SortColumn,
		SortDesc:   state.SortDesc,
	}
	rows := table.Sorted()
	index := min(max(state.Selected, 0), len(rows)-1)
	selected := rows[index]
	d.app.update(func(s *State) {
		s.DialogOpen = true
		s.Choice = 0
	})
	ranch.ShowModal(ranch.Modal{
		Content: &issueDialog{app: d.app, issue: selected},
		OnClose: func(result any) {
			resolve, _ := result.(bool)
			d.app.update(func(s *State) { s.DialogOpen = false })
			if resolve {
				d.app.toast("Marked resolved: "+selected.ID, "✓", d.app.colors.Success, 0)
			}
		},
	})
}

// issueDialog is the modal component that shows one issue and offers to
// resolve it.
type issueDialog struct {
	app   *App
	issue issue
}

// Render implements ranch.Component with the kit Dialog.
func (i *issueDialog) Render() ranch.Element {
	state := ranch.Use(i.app.state, func(state *State) State { return *state })
	colors := uikit.UseColors()
	return components.Dialog{
		Title: i.issue.ID,
		Message: fmt.Sprintf("%s\n\n%s · %d events · %d users · last seen %s",
			i.issue.Title, i.issue.Culprit, i.issue.Events, i.issue.Users, i.issue.LastSeen),
		Actions:  []string{"Close", "Resolve"},
		Selected: state.Choice,
		OnChange: func(index int) { i.app.update(func(state *State) { state.Choice = index }) },
		OnSelect: func(index int) { ranch.Pop(index == 1) },
		OnCancel: func() { ranch.Pop(nil) },
		Accent:   colors.Accent,
		Style:    colors.StreamStyle(),
		Width:    60,
	}
}

// Render implements ranch.Component: the sidebar or top navigation, the page
// header and content, the hint row, the dialog dim, and the toast overlay.
func (d *dashboard) Render() ranch.Element {
	d.focus.Use()
	state := ranch.Use(d.app.state, func(s *State) State { return *s })
	colors := uikit.UseColors()
	style := colors.StreamStyle()
	d.app.colors = colors
	d.app.toasts.Style = style
	size := ranch.TerminalSize()
	pad := responsivePadding(size.Width)

	main := d.mainPane(state, colors, style, size)
	var body ranch.Element
	if size.Width >= sidebarBreakpoint {
		body = ranch.Split{
			Axis:     ranch.SplitHorizontal,
			Size:     min(max(state.Sidebar, sidebarMin), sidebarMax),
			Min:      sidebarMin,
			Max:      sidebarMax,
			First:    d.sidebar(state, colors, style),
			Second:   main,
			OnResize: func(width int) { d.app.update(func(s *State) { s.Sidebar = width }) },
		}
	} else {
		body = ranch.Box{
			Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 1, Grow: 1, Shrink: 1},
			Children: []ranch.Element{d.navBar(state, colors, style), main},
		}
	}
	root := ranch.BoxStyle{
		Flex:    ranch.StyleFlexCol,
		Gap:     1,
		Padding: ranch.Padding{Top: 1, Bottom: 1, Left: pad, Right: pad},
	}
	if !d.app.inline {
		root.Height = size.Height
	}
	hints := components.Hints{
		Style: style,
		Items: []components.KeyHint{
			{Key: "tab", Label: "focus"},
			{Key: "↑↓", Label: "page"},
			{Key: "←→", Label: "range"},
			{Key: "enter", Label: "open"},
			{Key: "r", Label: "refresh"},
			{Key: "t", Label: "theme"},
			{Key: "l", Label: "logout"},
			{Key: "q", Label: "quit"},
		},
	}
	var page ranch.Element = ranch.Box{
		Style:    root,
		Children: []ranch.Element{body, hints},
	}
	// The page is muted through a painter overlay while the dialog is open.
	if state.DialogOpen {
		page = components.Overlay{Style: ranch.Style{Attrs: styleattr.Dim}, Child: page}
	}
	return d.app.toasts.Wrap(page)
}

// sidebar draws the fixed left navigation: the senter brand, the project, the
// page items, and the account block.
func (d *dashboard) sidebar(state State, colors uikit.Colors, style components.TextStyle) ranch.Element {
	brand := ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
		Children: []ranch.Element{
			ranch.Text{Style: ranch.TextStyle{Color: colors.Accent, Bold: true}, Child: "◈"},
			ranch.Text{Style: ranch.TextStyle{Color: colors.Foreground, Bold: true}, Child: "senter"},
		},
	}
	project := ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: "acme-labs"}
	module := ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: "web-frontend"}
	items := make([]ranch.Element, len(navItems))
	for i, item := range navItems {
		items[i] = d.navRow(i, item, state.Tab == i, colors)
	}
	account := ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 1},
		Children: []ranch.Element{
			ranch.Separator{Color: colors.BorderSubtle},
			ranch.Box{
				Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1, Align: ranch.AlignCenter},
				Children: []ranch.Element{
					components.Avatar{Name: state.User, Size: 2, Color: colors.Accent, Style: style},
					ranch.Box{
						Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol},
						Children: []ranch.Element{
							ranch.Text{Style: ranch.TextStyle{Color: colors.Foreground}, Child: state.User},
							ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: "l  sign out"},
						},
					},
				},
			},
		},
	}
	return ranch.Box{
		Style: ranch.BoxStyle{
			Flex:       ranch.StyleFlexCol,
			Gap:        1,
			Grow:       1,
			Padding:    ranch.Padding{Top: 1, Bottom: 1, Left: 1, Right: 1},
			Background: colors.Surface,
		},
		Children: []ranch.Element{
			brand,
			project,
			module,
			ranch.Separator{Color: colors.BorderSubtle},
			ranch.Box{Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 1}, Children: items},
			ranch.Spacer{},
			account,
		},
	}
}

// navBar draws the collapsed navigation row used on narrow terminals.
func (d *dashboard) navBar(state State, colors uikit.Colors, style components.TextStyle) ranch.Element {
	items := make([]ranch.Element, 0, len(navItems)+1)
	brand := ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1, Padding: ranch.Padding{Left: 1, Right: 1}},
		Children: []ranch.Element{
			ranch.Text{Style: ranch.TextStyle{Color: colors.Accent, Bold: true}, Child: "◈"},
			ranch.Text{Style: ranch.TextStyle{Color: colors.Foreground, Bold: true}, Child: "senter"},
		},
	}
	items = append(items, brand)
	for i, item := range navItems {
		items = append(items, d.navRow(i, item, state.Tab == i, colors))
	}
	return ranch.Wrap{Gap: 1, Children: items}
}

// navRow draws one navigation item. The active item fills with the accent
// color and the others draw a muted glyph with a foreground label.
func (d *dashboard) navRow(index int, item navItem, active bool, colors uikit.Colors) ranch.Element {
	box := ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1, Padding: ranch.Padding{Left: 1, Right: 1}}
	glyphColor, labelColor, background := colors.Muted, colors.Foreground, ranch.ColorDefault
	if active {
		box.Background = colors.Accent
		glyphColor, labelColor, background = colors.Background, colors.Background, colors.Accent
	}
	row := ranch.Box{
		Style: box,
		Children: []ranch.Element{
			ranch.Text{Style: ranch.TextStyle{Color: glyphColor, Background: background, Bold: active}, Child: item.Glyph},
			ranch.Text{Style: ranch.TextStyle{Color: labelColor, Background: background, Bold: active}, Child: item.Label},
		},
	}
	row.OnClick = func() {
		d.selectTab(index)
		d.focus.Set("nav")
	}
	return row
}

// mainPane draws the page heading, the range control, and the active page in
// a scroll view.
func (d *dashboard) mainPane(state State, colors uikit.Colors, style components.TextStyle, size ranch.Size) ranch.Element {
	index := min(max(state.Tab, 0), len(navItems)-1)
	heading := ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
		Children: []ranch.Element{
			ranch.Text{Style: ranch.TextStyle{Color: colors.Accent, Bold: true}, Child: navItems[index].Glyph},
			ranch.Text{Style: ranch.TextStyle{Color: colors.Foreground, Bold: true}, Child: navItems[index].Label},
			ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: "· acme-labs / web-frontend · focus " + d.focus.Active()},
		},
	}
	control := components.SegmentedControl{
		Options:  rangeLabels[:],
		Selected: state.Range,
		Focus:    d.focus,
		ID:       "range",
		OnChange: func(index int) {
			d.app.update(func(s *State) { s.Range = index })
			d.app.toast("Range: "+rangeLabels[index], "●", colors.Info, 0)
		},
		Style: style,
	}
	var top ranch.Element
	if size.Width >= 96 {
		top = ranch.Box{
			Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 2, Justify: ranch.JustifySpaceBetween},
			Children: []ranch.Element{heading, control},
		}
	} else {
		top = ranch.Box{
			Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 1},
			Children: []ranch.Element{heading, control},
		}
	}
	var content ranch.Element
	switch index {
	case pagePerformance:
		content = d.performancePage(colors, style)
	case pageReleases:
		content = d.releasesPage(colors, style)
	default:
		content = d.issuesPage(colors, style, state)
	}
	scroll := ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol, Grow: 1, Shrink: 1},
		Children: []ranch.Element{
			ranch.ScrollView{Offset: d.scroll, Child: content},
		},
	}
	return ranch.Box{
		Style: ranch.BoxStyle{
			Flex:    ranch.StyleFlexCol,
			Gap:     1,
			Grow:    1,
			Shrink:  1,
			Padding: ranch.Padding{Left: 1},
		},
		Children: []ranch.Element{
			top,
			ranch.Separator{Color: colors.BorderSubtle},
			scroll,
		},
	}
}

// issuesPage draws the issue metric cards and the issue table.
func (d *dashboard) issuesPage(colors uikit.Colors, style components.TextStyle, state State) ranch.Element {
	stats := statsByRange[min(max(state.Range, 0), len(statsByRange)-1)]
	unresolved := 0
	for _, item := range issues {
		if item.Status == "unresolved" {
			unresolved++
		}
	}
	cards := []ranch.Element{
		components.Stat{
			Label:      "Events",
			Value:      stats.Events,
			Trend:      "▲",
			Delta:      stats.EventsUp,
			TrendColor: colors.Info,
			Extra:      chart.ColumnChart{Columns: eventSpark, Height: 3, BarWidth: 2, Style: style},
			Style:      style,
		},
		components.Stat{
			Label:      "Users affected",
			Value:      stats.Users,
			Trend:      "▲",
			Delta:      stats.UsersUp,
			TrendColor: colors.Warning,
			Style:      style,
		},
		components.Stat{
			Label:      "Crash-free sessions",
			Value:      stats.CrashFree,
			Trend:      "▲",
			Delta:      stats.CrashUp,
			TrendColor: colors.Success,
			Style:      style,
		},
		components.Stat{
			Label:      "Unresolved",
			Value:      fmt.Sprintf("%d", unresolved),
			Trend:      "●",
			Delta:      "needs triage",
			TrendColor: colors.Danger,
			Style:      style,
		},
	}
	table := components.DataTable[issue]{
		Columns:    issueColumns(colors, style),
		Rows:       issues,
		Page:       state.Page,
		PageSize:   issuePageSize,
		SortColumn: state.SortColumn,
		SortDesc:   state.SortDesc,
		Selected:   state.Selected,
		Focus:      d.focus,
		ID:         "table",
		OnSort: func(column int, desc bool) {
			d.app.update(func(s *State) {
				s.SortColumn = column
				s.SortDesc = desc
				s.Page = 0
				s.Selected = 0
			})
		},
		OnPage: func(page int) {
			d.app.update(func(s *State) {
				s.Page = page
				s.Selected = page * issuePageSize
			})
		},
		OnSelect: func(index int) { d.app.update(func(s *State) { s.Selected = index }) },
		Style:    style,
	}
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 1},
		Children: []ranch.Element{
			components.Grid{Children: cards, Columns: 4, MinWidth: 22, Gap: 2},
			components.Card{
				Style: style,
				Children: []ranch.Element{
					components.CardHeader{Title: "Issues", Meta: fmt.Sprintf("%d unresolved", unresolved), Style: style},
					components.CardBody{Content: table},
					components.CardFooter{Text: fmt.Sprintf("%d issues", len(issues)), Meta: "click a title to sort", Style: style},
				},
			},
		},
	}
}

// issueColumns builds the Issues table columns with their sort orders.
func issueColumns(colors uikit.Colors, style components.TextStyle) []components.DataTableColumn[issue] {
	return []components.DataTableColumn[issue]{
		{
			Title: "ISSUE",
			Width: 8,
			Less:  func(a, b issue) bool { return a.ID < b.ID },
			Cell:  func(item issue, _ int) ranch.Element { return ranch.Text{Child: item.ID} },
		},
		{
			Title: "TITLE",
			Less:  func(a, b issue) bool { return a.Title < b.Title },
			Cell:  func(item issue, _ int) ranch.Element { return ranch.Text{Child: item.Title} },
		},
		{
			Title: "EVENTS",
			Width: 6,
			Align: ranch.TableAlignRight,
			Less:  func(a, b issue) bool { return a.Events < b.Events },
			Cell:  func(item issue, _ int) ranch.Element { return ranch.Text{Child: fmt.Sprintf("%d", item.Events)} },
		},
		{
			Title: "USERS",
			Width: 5,
			Align: ranch.TableAlignRight,
			Less:  func(a, b issue) bool { return a.Users < b.Users },
			Cell:  func(item issue, _ int) ranch.Element { return ranch.Text{Child: fmt.Sprintf("%d", item.Users)} },
		},
		{
			Title: "LAST SEEN",
			Width: 9,
			Align: ranch.TableAlignRight,
			Less:  func(a, b issue) bool { return a.Age < b.Age },
			Cell:  func(item issue, _ int) ranch.Element { return ranch.Text{Child: item.LastSeen} },
		},
		{
			Title: "STATUS",
			Width: 12,
			Less:  func(a, b issue) bool { return a.Status < b.Status },
			Cell: func(item issue, _ int) ranch.Element {
				return components.Badge{Text: strings.ToUpper(item.Status), Background: statusColor(colors, item.Status), Style: style}
			},
		},
	}
}

// performancePage draws the latency cards, the endpoint and traffic charts,
// and the slow transaction timeline.
func (d *dashboard) performancePage(colors uikit.Colors, style components.TextStyle) ranch.Element {
	cards := []ranch.Element{
		components.Stat{Label: "p95 latency", Value: "412 ms", Trend: "▲", Delta: "6.2%", TrendColor: colors.Warning, Style: style},
		components.Stat{Label: "Throughput", Value: "2.4k req/s", Trend: "▲", Delta: "3.8%", TrendColor: colors.Success, Style: style},
		components.Stat{Label: "Apdex", Value: "0.92", Trend: "▼", Delta: "0.03", TrendColor: colors.Danger, Style: style},
		components.Stat{Label: "Slow transactions", Value: "3", Trend: "●", Delta: "over 400 ms", TrendColor: colors.Danger, Style: style},
	}
	panels := []ranch.Element{
		components.Panel{
			Title:   "Slowest endpoints",
			Content: chart.BarChart{Bars: endpointLatency, Width: 12, Label: true, Style: style},
			Style:   style,
		},
		components.Panel{
			Title:   "Requests per minute",
			Content: chart.ColumnChart{Columns: requestsPerMinute, Height: 6, BarWidth: 2, Style: style},
			Style:   style,
		},
		components.Panel{
			Title: "Browser mix",
			Content: chart.Donut{
				Slices: []chart.Slice{
					{Label: "Chrome", Value: 62, Color: colors.Accent},
					{Label: "Safari", Value: 18, Color: colors.Info},
					{Label: "Firefox", Value: 11, Color: colors.Secondary},
					{Label: "Edge", Value: 9, Color: colors.Muted},
				},
				Width:  18,
				Height: 8,
				Legend: true,
				Style:  style,
			},
			Style: style,
		},
	}
	transactions := components.Timeline{
		Items: []components.TimelineItem{
			{Time: "12:41", Glyph: "●", Color: colors.Danger, Title: "POST /api/checkout 1.82s", Detail: "web-frontend · 4.2k transactions"},
			{Time: "12:36", Glyph: "●", Color: colors.Warning, Title: "GET /api/cart 640 ms", Detail: "web-frontend · 18.1k transactions"},
			{Time: "12:20", Glyph: "●", Color: colors.Warning, Title: "GET /api/search 512 ms", Detail: "web-frontend · 9.4k transactions"},
			{Time: "11:58", Glyph: "●", Color: colors.Info, Title: "GET /api/orders 188 ms", Detail: "web-frontend · 6.2k transactions"},
		},
		TimeWidth: 5,
		Style:     style,
	}
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 1},
		Children: []ranch.Element{
			components.Grid{Children: cards, Columns: 4, MinWidth: 22, Gap: 2},
			components.Grid{Children: panels, Columns: 3, MinWidth: 30, Gap: 2},
			components.Panel{Title: "Slow transactions", Content: transactions, Style: style},
		},
	}
}

// releasesPage draws the release timeline and the issue counts per release.
func (d *dashboard) releasesPage(colors uikit.Colors, style components.TextStyle) ranch.Element {
	items := make([]components.TimelineItem, len(releases))
	columns := make([]chart.Bar, len(releases))
	for i, release := range releases {
		glyph, color := "●", colors.Success
		if release.NewIssues > 0 {
			glyph, color = "▲", colors.Danger
		}
		detail := fmt.Sprintf("%d new · %d resolved", release.NewIssues, release.Resolved)
		items[i] = components.TimelineItem{
			Time:   release.At,
			Glyph:  glyph,
			Color:  color,
			Title:  release.Version,
			Detail: detail,
		}
		columns[i] = chart.Bar{Value: float64(release.NewIssues)}
	}
	newIssues, resolved := 0, 0
	for _, release := range releases {
		newIssues += release.NewIssues
		resolved += release.Resolved
	}
	cards := []ranch.Element{
		components.Stat{Label: "Latest release", Value: releases[0].Version, Trend: "●", Delta: releases[0].At, TrendColor: colors.Info, Style: style},
		components.Stat{Label: "Releases", Value: fmt.Sprintf("%d", len(releases)), Trend: "●", Delta: "this month", TrendColor: colors.Info, Style: style},
		components.Stat{Label: "New issues", Value: fmt.Sprintf("%d", newIssues), Trend: "▲", Delta: "introduced", TrendColor: colors.Danger, Style: style},
		components.Stat{Label: "Resolved", Value: fmt.Sprintf("%d", resolved), Trend: "▼", Delta: "closed", TrendColor: colors.Success, Style: style},
	}
	panels := []ranch.Element{
		components.Panel{Title: "New issues per release", Content: chart.ColumnChart{Columns: columns, Height: 5, BarWidth: 6, Style: style}, Style: style},
		components.Panel{Title: "Recent releases", Content: components.Timeline{Items: items, TimeWidth: 6, Style: style}, Style: style},
	}
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 1},
		Children: []ranch.Element{
			components.Grid{Children: cards, Columns: 4, MinWidth: 22, Gap: 2},
			components.Grid{Children: panels, Columns: 2, MinWidth: 34, Gap: 2},
		},
	}
}

// statusColor picks the badge background for an issue status.
func statusColor(colors uikit.Colors, status string) ranch.Color {
	switch status {
	case "resolved":
		return colors.Success
	case "ignored":
		return colors.Muted
	}
	return colors.Danger
}

// responsivePadding narrows the page padding on small terminals.
func responsivePadding(width int) int {
	if width < 48 {
		return 1
	}
	return 2
}
