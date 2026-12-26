// Command form-kit shows the kit's form and navigation controls: Field,
// Checkbox, Switch, RadioGroup, Select, Tabs, and Tree. Every control is
// controlled by the application state store and shares one ranch.Focus
// manager, so Tab moves between controls and each control handles its own keys
// while focused.
//
// The app is wrapped in MaterialKit: colors come from the active theme and
// space cycles themes.
//
// Press Tab and Shift+Tab to move focus, arrows to change values, Enter or
// Space to toggle, and q or Esc to quit. Pass -inline to draw inline instead
// of on the alternate screen.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch-ui-kit"
	"github.com/bluespada/ranch-ui-kit/components"
	"github.com/bluespada/ranch-ui-kit/components/chart"
	"github.com/bluespada/ranch-ui-kit/themes"
	styleattr "github.com/bluespada/ranch/pkg/style"
)

const (
	tabForm     = 0
	tabTree     = 1
	tabShowcase = 2
	tabAbout    = 3
)

// State is the form state owned by the application.
type State struct {
	Email           string
	EmailSubmitted  bool
	EmailUpdates    bool
	Streaming       bool
	SelectAll       bool
	SelectAllMixed  bool
	Density         string
	Model           string
	ModelOpen       bool
	Budget          float64
	Tab             int
	TabsBoxed       bool
	TreeSelected    string
	TreeExpanded    map[string]bool
	CollapsibleOpen bool
	ResetChoice     int
	DialogOpen      bool
}

// App is the application component.
type App struct {
	state    *ranch.Store[State]
	theme    *ranch.Store[int]
	scroll   *ranch.Store[int]
	toasts   *components.ToastProvider
	names    []string
	themes   []uikit.Theme
	focus    *ranch.Focus
	fileTree []components.TreeItem
	inline   bool
}

// colors reports the palette of the active theme without storing a copy in
// component state.
func (app *App) colors() uikit.Colors {
	index := app.theme.Get()
	if index < 0 || index >= len(app.themes) {
		return uikit.Colors{}
	}
	return app.themes[index].Colors()
}

// OnKey implements ranch.KeyHandler: Tab moves focus, v toggles the tab
// variant, Space cycles themes, Enter submits the email field, and q or Esc
// quits. Control keys reach the focused element first through element key
// routing.
func (app *App) OnKey(key ranch.Key) bool {
	if key.Mods != 0 || key.Kind == ranch.KeyRelease {
		return false
	}
	if app.state.Get().DialogOpen {
		return false
	}
	if app.focus.HandleKey(key) {
		return true
	}
	switch key.Code {
	case ranch.KeyEnter:
		if app.focus.Active() == "email" {
			app.submitEmail()
			return true
		}
	case ranch.KeySpace:
		app.theme.Update(func(index *int) { *index = (*index + 1) % len(app.names) })
		name := app.names[app.theme.Get()]
		uikit.SetTheme(name)
		app.toasts.Style = app.colors().StreamStyle()
		app.toast("Theme: "+name, "●", app.colors().Info, 2*time.Second)
		return true
	case 'd':
		app.openResetDialog()
		return true
	case 'v':
		app.update(func(s *State) { s.TabsBoxed = !s.TabsBoxed })
		return true
	case 'c':
		app.update(func(s *State) { s.CollapsibleOpen = !s.CollapsibleOpen })
		return true
	case ranch.KeyQ, ranch.KeyEsc:
		ranch.Quit()
		return true
	}
	return false
}

// submitEmail validates the email field and reports the result in a toast.
func (app *App) submitEmail() {
	app.update(func(s *State) { s.EmailSubmitted = true })
	email := app.state.Get().Email
	if !strings.Contains(email, "@") {
		app.toast("Enter a valid email address", "✕", app.colors().Danger, 0)
		return
	}
	app.toast("Email saved: "+email, "✓", app.colors().Success, 0)
}

// toast shows a message in the corner popup. A zero duration uses the provider
// default.
func (app *App) toast(message, glyph string, color ranch.Color, duration time.Duration) {
	app.toasts.Show(components.Toast{
		Message:  message,
		Glyph:    glyph,
		Color:    color,
		Duration: duration,
	})
}

// openResetDialog opens the reset confirmation popup. OnClose resets the form
// fields when the Reset action is chosen and leaves the rest of the state alone.
func (app *App) openResetDialog() {
	app.update(func(s *State) {
		s.ResetChoice = 0
		s.DialogOpen = true
	})
	ranch.ShowModal(ranch.Modal{
		Content: &resetDialog{app: app},
		OnClose: func(result any) {
			confirmed, _ := result.(bool)
			app.update(func(s *State) {
				s.DialogOpen = false
				if !confirmed {
					return
				}
				s.Email = ""
				s.EmailSubmitted = false
				s.EmailUpdates = false
				s.Streaming = false
				s.SelectAll = false
				s.SelectAllMixed = false
				s.Density = "comfortable"
				s.Model = "balanced"
				s.Budget = 0.62
			})
			if confirmed {
				app.toast("Form reset", "↺", app.colors().Success, 0)
			}
		},
	})
}

// resetDialog is the modal component that confirms clearing the form fields.
type resetDialog struct {
	app *App
}

// Render implements ranch.Component with the kit Dialog.
func (d *resetDialog) Render() ranch.Element {
	state := d.app.state.Use()
	colors := uikit.UseColors()
	return components.Dialog{
		Title:    "Reset form?",
		Message:  "This clears the email, toggles, density, model, and budget on the Form tab.",
		Actions:  []string{"Cancel", "Reset"},
		Selected: state.ResetChoice,
		OnChange: func(index int) { d.app.update(func(s *State) { s.ResetChoice = index }) },
		OnSelect: func(index int) { ranch.Pop(index == 1) },
		OnCancel: func() { ranch.Pop(nil) },
		Accent:   colors.Accent,
		Style:    colors.StreamStyle(),
		Width:    44,
	}
}

// Render implements ranch.Component.
func (app *App) Render() ranch.Element {
	app.focus.Use()
	themeIndex := ranch.Use(app.theme, func(index *int) int { return *index })
	state := app.state.Use()
	theme := uikit.UseTheme()
	colors := uikit.UseColors()
	style := colors.StreamStyle()
	size := ranch.TerminalSize()
	pad := responsivePadding(size.Width)

	tabs := components.Tabs{
		Tabs: []components.Tab{
			{Label: "Form"},
			{Label: "Tree"},
			{Label: "Showcase"},
			{Label: "About"},
		},
		Active:  state.Tab,
		Focus:   app.focus,
		ID:      "tabs",
		Variant: components.TabVariantUnderline,
		OnChange: func(index int) {
			app.update(func(s *State) { s.Tab = index })
			app.scroll.Set(0)
			app.focusOrder()
		},
		Style: style,
	}
	// Build only the active page, so a hidden tab never measures its widgets
	// (a chart or code block) on every frame.
	switch state.Tab {
	case tabTree:
		tabs.Tabs[tabTree].Content = app.treePage(colors, style, state)
	case tabShowcase:
		tabs.Tabs[tabShowcase].Content = app.showcasePage(colors, style, state)
	case tabAbout:
		tabs.Tabs[tabAbout].Content = ranch.Box{
			Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol},
			Children: []ranch.Element{
				ranch.Text{Style: ranch.TextStyle{Color: colors.Foreground}, Child: "ranch-ui-kit form controls: Field, Checkbox, Switch, RadioGroup, Select, Tabs, Tree."},
				ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: "Each control is a controlled element with a Focus and ID from ranch.Focus."},
			},
		}
	default:
		tabs.Tabs[tabForm].Content = app.formPage(colors, style, state)
	}
	if state.TabsBoxed {
		tabs.Variant = components.TabVariantBoxed
	}

	title := ranch.Text{Style: ranch.TextStyle{Bold: true, Color: colors.Accent}, Child: "form-kit"}
	label := ranch.Text{
		Style: ranch.TextStyle{Color: colors.Muted},
		Child: fmt.Sprintf("%s (%d/%d) · focus %s",
			theme.Name(), themeIndex+1, len(app.names), app.focus.Active()),
	}
	var header ranch.Element
	if size.Width < 64 {
		header = ranch.Box{
			Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol},
			Children: []ranch.Element{title, label},
		}
	} else {
		header = ranch.Box{
			Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow, Justify: ranch.JustifySpaceBetween},
			Children: []ranch.Element{title, label},
		}
	}

	root := ranch.BoxStyle{
		Flex:    ranch.StyleFlexCol,
		Gap:     1,
		Padding: ranch.Padding{Top: 1, Bottom: 1, Left: pad, Right: pad},
	}
	if !app.inline {
		root.Height = size.Height
	}
	scroll := ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol, Grow: 1, Shrink: 1},
		Children: []ranch.Element{
			ranch.ScrollView{Offset: app.scroll, Child: tabs},
		},
	}
	var page ranch.Element = ranch.Box{
		Style: root,
		Children: []ranch.Element{
			header,
			scroll,
			components.Hints{
				Style: style,
				Items: []components.KeyHint{
					{Key: "tab", Label: "focus"},
					{Key: "space", Label: "theme"},
					{Key: "d", Label: "dialog"},
					{Key: "v", Label: fmt.Sprintf("tabs (%s)", map[bool]string{true: "boxed", false: "underline"}[state.TabsBoxed])},
					{Key: "c", Label: "collapse"},
					{Key: "q", Label: "quit"},
				},
			},
		},
	}
	// The page is muted through a painter overlay while the dialog is open, so
	// the popup stands out without rebuilding the page styles.
	if state.DialogOpen {
		page = components.Overlay{Style: ranch.Style{Attrs: styleattr.Dim}, Child: page}
	}
	return app.toasts.Wrap(page)
}

// formPage draws the form tab with one Field per control.
func (app *App) formPage(colors uikit.Colors, style components.TextStyle, state State) ranch.Element {
	emailError := ""
	if state.EmailSubmitted && !strings.Contains(state.Email, "@") {
		emailError = "enter a valid email address"
	}
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 1},
		Children: []ranch.Element{
			components.Field{
				Label:       "Email",
				Required:    true,
				Description: "We only use it for receipts.",
				Error:       emailError,
				Child: ranch.Input{
					Value:       state.Email,
					Placeholder: "you@example.com",
					Focused:     app.focus.Active() == "email",
					Style: ranch.InputStyle{
						Color:       colors.Foreground,
						Placeholder: colors.Muted,
						Cursor:      colors.Accent,
					},
					OnClick: func() { app.focus.Set("email") },
					OnChange: func(value string) {
						app.update(func(s *State) {
							s.Email = value
							s.EmailSubmitted = false
						})
					},
				},
				Style: style,
			},
			components.Field{
				Label:       "Email updates",
				Description: "Send a digest when a long run finishes.",
				Child: components.Checkbox{
					Label:    "Subscribe",
					Checked:  state.EmailUpdates,
					Focus:    app.focus,
					ID:       "updates",
					OnChange: func(next bool) { app.update(func(s *State) { s.EmailUpdates = next }) },
					Style:    style,
				},
				Style: style,
			},
			components.Field{
				Label:       "Streaming",
				Description: "Fade answers in rune by rune.",
				Child: components.Switch{
					Label:    "Stream responses",
					On:       state.Streaming,
					Focus:    app.focus,
					ID:       "stream",
					OnChange: func(next bool) { app.update(func(s *State) { s.Streaming = next }) },
					Style:    style,
				},
				Style: style,
			},
			components.Checkbox{
				Label:         "Select all",
				Checked:       state.SelectAll,
				Indeterminate: state.SelectAllMixed,
				Focus:         app.focus,
				ID:            "all",
				OnChange: func(next bool) {
					app.update(func(s *State) {
						s.SelectAllMixed = false
						s.SelectAll = next
						s.EmailUpdates = next
						s.Streaming = next
					})
				},
				Style: style,
			},
			components.Field{
				Label: "Density",
				Child: components.RadioGroup{
					Options: []components.RadioOption{
						{Value: "compact", Label: "Compact"},
						{Value: "comfortable", Label: "Comfortable"},
						{Value: "spacious", Label: "Spacious", Disabled: true},
					},
					Value:    state.Density,
					Focus:    app.focus,
					ID:       "density",
					OnChange: func(next string) { app.update(func(s *State) { s.Density = next }) },
					Style:    style,
				},
				Style: style,
			},
			components.Field{
				Label:       "Model",
				Description: "Which model answers new prompts.",
				Child: components.Select{
					Options: []components.SelectOption{
						{Value: "fast", Label: "Fast"},
						{Value: "balanced", Label: "Balanced"},
						{Value: "deep", Label: "Deep reasoning"},
					},
					Value:        state.Model,
					Open:         state.ModelOpen,
					Focus:        app.focus,
					ID:           "model",
					OnChange:     func(next string) { app.update(func(s *State) { s.Model = next }) },
					OnOpenChange: func(open bool) { app.update(func(s *State) { s.ModelOpen = open }) },
					Style:        style,
				},
				Style: style,
			},
			components.Field{
				Label:       "Context budget",
				Description: "Share of the context window kept free.",
				Child: components.Slider{
					Value:    state.Budget,
					Width:    24,
					Label:    true,
					Focus:    app.focus,
					ID:       "budget",
					OnChange: func(next float64) { app.update(func(s *State) { s.Budget = next }) },
					Style:    style,
				},
				Style: style,
			},
		},
	}
}

// showcasePage draws the kit widgets in a responsive grid: three columns on a
// wide terminal, two on a medium one, and one on a narrow one.
func (app *App) showcasePage(colors uikit.Colors, style components.TextStyle, state State) ranch.Element {
	width := contentWidth()
	const (
		cellGap = 2
		minCell = 20
	)
	cols := 1
	switch {
	case width >= 3*minCell+2*cellGap:
		cols = 3
	case width >= 2*minCell+cellGap:
		cols = 2
	}
	cell := max((width-cellGap*(cols-1))/cols, 10)
	cells := []struct {
		title   string
		content ranch.Element
	}{
		{"Spinner", components.Spinner{Label: "running", Style: style}},
		{"Badges", ranch.Wrap{
			Gap: 1,
			Children: []ranch.Element{
				components.Badge{Text: "done", Background: colors.Success, Color: colors.Background, Style: style},
				components.Badge{Text: "warn", Background: colors.Warning, Color: colors.Background, Style: style},
				components.Badge{Text: "error", Background: colors.Danger, Color: colors.Background, Style: style},
			},
		}},
		{"Progress", components.Progress{Value: 0.62, Width: max(cell-10, 8), Label: true, Style: style}},
		{"Slider", components.Slider{Value: state.Budget, Width: max(cell-10, 8), Label: true, Style: style}},
		{"Bar chart", chart.BarChart{
			Bars:  []chart.Bar{{Label: "in", Value: 64}, {Label: "out", Value: 32}},
			Width: max(cell-14, 8),
			Label: true,
			Style: style,
		}},
		{"Columns", chart.ColumnChart{
			Columns: []chart.Bar{
				{Label: "a", Value: 5},
				{Label: "b", Value: 8},
				{Label: "c", Value: 3},
				{Label: "d", Value: 6},
			},
			Height: 5,
			Style:  style,
		}},
		{"Candlestick", chart.Candlestick{
			Candles: []chart.Candle{
				{Open: 1, High: 3, Low: 0.5, Close: 2},
				{Open: 2, High: 2.5, Low: 1, Close: 1.2},
				{Open: 1.2, High: 4, Low: 1, Close: 3.5},
				{Open: 3.5, High: 4.2, Low: 2.8, Close: 3},
				{Open: 3, High: 5, Low: 2.5, Close: 4.5},
				{Open: 4.5, High: 5.2, Low: 3.5, Close: 3.8},
				{Open: 3.8, High: 4.6, Low: 3, Close: 4.2},
				{Open: 4.2, High: 6, Low: 4, Close: 5.5},
				{Open: 5.5, High: 5.8, Low: 4.2, Close: 4.6},
				{Open: 4.6, High: 6.5, Low: 4.5, Close: 6},
			},
			Height: 9,
			Style:  style,
		}},
		{"Donut", chart.Donut{
			Slices: []chart.Slice{
				{Label: "a", Value: 60},
				{Label: "b", Value: 25},
				{Label: "c", Value: 15},
			},
			Width:  min(max(cell-4, 8), 14),
			Height: 6,
			Legend: true,
			Style:  style,
		}},
		{"Collapsible", components.Collapsible{
			Title:   "Details",
			Open:    state.CollapsibleOpen,
			Style:   style,
			Content: ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: "Press c to toggle."},
		}},
		{"Code", components.CodeBlock{Lang: "go", Code: "func add(a, b int) int {\n\treturn a + b\n}", Style: colors.MarkdownStyle()}},
		{"Diff", components.Diff{
			Style:   colors.DiffStyle(),
			Content: "@@ -1,2 +1,2 @@\n func main() {\n-\tfmt.Println(\"hello\")\n+\tfmt.Println(\"hi\")\n }\n",
		}},
		{"Tool call", components.ToolCall{Name: "grep", Args: "UseTheme", Result: "3 matches", Elapsed: 1200 * time.Millisecond, Style: style}},
		{"Empty state", components.EmptyState{Glyph: "∅", Title: "Nothing here", Hint: "pick a file", Style: style}},
		{"Panel", ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: "bordered container"}},
		{"Card", components.Card{
			Width: max(cell-6, 10),
			Style: style,
			Children: []ranch.Element{
				components.CardHeader{Title: "Card", Meta: "rounded", Style: style},
				components.CardBody{Content: ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: "header, body, footer"}},
				components.CardFooter{Text: "footer", Meta: "square", Style: style},
			},
		}},
	}
	rows := make([]ranch.Element, 0, (len(cells)+cols-1)/cols)
	constraints := ranch.Constraints{MaxWidth: cell}
	for start := 0; start < len(cells); start += cols {
		end := min(start+cols, len(cells))
		panels := make([]components.Card, 0, end-start)
		rowHeight := 0
		for _, entry := range cells[start:end] {
			card := components.Card{
				Border: colors.Border,
				Style:  style,
				Children: []ranch.Element{
					components.CardHeader{Title: entry.title, Style: style},
					components.CardBody{Content: entry.content},
				},
			}
			panels = append(panels, card)
			rowHeight = max(rowHeight, card.Measure(constraints).Height)
		}
		cellsRow := make([]ranch.Element, 0, len(panels))
		for _, card := range panels {
			card.Height = rowHeight
			card.Width = cell
			cellsRow = append(cellsRow, card)
		}
		rows = append(rows, ranch.Box{
			Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: cellGap, Align: ranch.AlignStart},
			Children: cellsRow,
		})
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 1},
		Children: rows,
	}
}

// responsivePadding is the horizontal page padding for the terminal width.
func responsivePadding(width int) int {
	if width < 48 {
		return 1
	}
	return 2
}

// contentWidth is the page width inside the responsive padding.
func contentWidth() int {
	width := ranch.TerminalSize().Width
	return max(width-2*responsivePadding(width), 1)
}

// treePage draws the tree tab.
func (app *App) treePage(colors uikit.Colors, style components.TextStyle, state State) ranch.Element {
	return components.Field{
		Label:       "Workspace",
		Description: "Up and down move, right expands, left collapses.",
		Child: components.Tree{
			Items:    app.fileTree,
			Expanded: state.TreeExpanded,
			Selected: state.TreeSelected,
			Focus:    app.focus,
			ID:       "tree",
			OnSelect: func(id string) { app.update(func(s *State) { s.TreeSelected = id }) },
			OnToggle: func(id string, expanded bool) {
				app.update(func(s *State) {
					next := make(map[string]bool, len(s.TreeExpanded)+1)
					for key, value := range s.TreeExpanded {
						next[key] = value
					}
					next[id] = expanded
					s.TreeExpanded = next
				})
			},
			Style: style,
		},
		Style: style,
	}
}

// update applies fn to the state store.
func (app *App) update(fn func(s *State)) {
	app.state.Update(fn)
}

// focusOrder sets the focus order for the active tab and focuses the tab bar,
// so only controls that are on screen are reachable with Tab.
func (app *App) focusOrder() {
	tab := app.state.Get().Tab
	order := []string{"tabs"}
	switch tab {
	case tabForm:
		order = append(order, "email", "updates", "stream", "all", "density", "model", "budget")
	case tabTree:
		order = append(order, "tree")
	}
	app.focus.SetOrder(order...)
	app.focus.Set(order[0])
}

// newApp builds the app and the MaterialKit provider around it.
func newApp() (ranch.Component, *App, error) {
	app := &App{
		state: ranch.NewStore(State{
			SelectAllMixed:  true,
			Density:         "comfortable",
			Model:           "balanced",
			Budget:          0.62,
			TreeSelected:    "theme-kit",
			TreeExpanded:    map[string]bool{"examples": true},
			CollapsibleOpen: true,
		}),
		theme:  ranch.NewStore(0),
		scroll: ranch.NewStore(0),
		toasts: components.NewToastProvider(components.ToastBottomRight, 3*time.Second),
		focus:  ranch.NewFocus("tabs", "email", "updates", "stream", "all", "density", "model", "budget"),
		fileTree: []components.TreeItem{
			{ID: "examples", Label: "examples", Children: []components.TreeItem{
				{ID: "ai-chat", Label: "ai-chat"},
				{ID: "theme-kit", Label: "theme-kit"},
				{ID: "glitch-stream", Label: "glitch-stream"},
			}},
			{ID: "components", Label: "components", Children: []components.TreeItem{
				{ID: "message", Label: "message.go"},
				{ID: "tabs", Label: "tabs.go"},
				{ID: "tree", Label: "tree.go"},
			}},
			{ID: "readme", Label: "README.md"},
		},
	}
	provider, err := uikit.MaterialKit(app, uikit.Options{
		Themes:       themes.All(),
		DefaultTheme: "default",
	})
	if err != nil {
		return nil, nil, err
	}
	list := provider.Themes()
	app.names = make([]string, len(list))
	app.themes = list
	for i, theme := range list {
		app.names[i] = theme.Name()
	}
	app.toasts.Style = provider.Theme().Colors().StreamStyle()
	return provider, app, nil
}

func main() {
	inline := flag.Bool("inline", false, "draw inline instead of on the alternate screen")
	flag.Parse()
	mode := ranch.AltRenderer
	if *inline {
		mode = ranch.InlineRenderer
	}
	provider, app, err := newApp()
	if err != nil {
		fmt.Fprintln(os.Stderr, "form-kit:", err)
		os.Exit(1)
	}
	app.inline = *inline

	render, err := ranch.New(ranch.Options{
		ScreenMode:   mode,
		MaxFPS:       30,
		DisableMouse: *inline,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "form-kit:", err)
		os.Exit(1)
	}
	defer render.Close()

	if err := render.Render(provider); err != nil {
		fmt.Fprintln(os.Stderr, "form-kit:", err)
		os.Exit(1)
	}
}
