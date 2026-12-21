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
	"github.com/bluespada/ranch-ui-kit/themes"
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
	Tab             int
	TabsBoxed       bool
	TreeSelected    string
	TreeExpanded    map[string]bool
	CollapsibleOpen bool
}

// App is the application component.
type App struct {
	state    *ranch.Store[State]
	theme    *ranch.Store[int]
	names    []string
	focus    *ranch.Focus
	fileTree []components.TreeItem
}

// OnKey implements ranch.KeyHandler: Tab moves focus, v toggles the tab
// variant, Space cycles themes, Enter submits the email field, and q or Esc
// quits. Control keys reach the focused element first through element key
// routing.
func (app *App) OnKey(key ranch.Key) bool {
	if key.Mods != 0 || key.Kind == ranch.KeyRelease {
		return false
	}
	if app.focus.HandleKey(key) {
		return true
	}
	switch key.Code {
	case ranch.KeyEnter:
		if app.focus.Active() == "email" {
			app.update(func(s *State) { s.EmailSubmitted = true })
			return true
		}
	case ranch.KeySpace:
		app.theme.Update(func(index *int) { *index = (*index + 1) % len(app.names) })
		uikit.SetTheme(app.names[app.theme.Get()])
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

// Render implements ranch.Component.
func (app *App) Render() ranch.Element {
	app.focus.Use()
	themeIndex := ranch.Use(app.theme, func(index *int) int { return *index })
	state := ranch.Use(app.state, func(s *State) State { return *s })
	theme := uikit.UseTheme()
	colors := uikit.UseColors()
	style := colors.StreamStyle()

	formPage := app.formPage(colors, style, state)
	treePage := app.treePage(colors, style, state)
	showcasePage := app.showcasePage(colors, style, state)
	aboutPage := ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol},
		Children: []ranch.Element{
			ranch.Text{Style: ranch.TextStyle{Color: colors.Foreground}, Child: "ranch-ui-kit form controls: Field, Checkbox, Switch, RadioGroup, Select, Tabs, Tree."},
			ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: "Each control is a controlled element with a Focus and ID from ranch.Focus."},
		},
	}
	tabs := components.Tabs{
		Tabs: []components.Tab{
			{Label: "Form", Content: formPage},
			{Label: "Tree", Content: treePage},
			{Label: "Showcase", Content: showcasePage},
			{Label: "About", Content: aboutPage},
		},
		Active:  state.Tab,
		Focus:   app.focus,
		ID:      "tabs",
		Variant: components.TabVariantUnderline,
		OnChange: func(index int) {
			app.update(func(s *State) { s.Tab = index })
			app.focusOrder()
		},
		Style: style,
	}
	if state.TabsBoxed {
		tabs.Variant = components.TabVariantBoxed
	}

	return ranch.Box{
		Style: ranch.BoxStyle{
			Flex:    ranch.StyleFlexCol,
			Gap:     1,
			Padding: ranch.Padding{Top: 1, Bottom: 1, Left: 2, Right: 2},
		},
		Children: []ranch.Element{
			ranch.Box{
				Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Justify: ranch.JustifySpaceBetween},
				Children: []ranch.Element{
					ranch.Text{Style: ranch.TextStyle{Bold: true, Color: colors.Accent}, Child: "form-kit"},
					ranch.Text{
						Style: ranch.TextStyle{Color: colors.Muted},
						Child: fmt.Sprintf("%s (%d/%d) · focus %s",
							theme.Name(), themeIndex+1, len(app.names), app.focus.Active()),
					},
				},
			},
			tabs,
			components.Hints{
				Style: style,
				Items: []components.KeyHint{
					{Key: "tab", Label: "focus"},
					{Key: "space", Label: "theme"},
					{Key: "v", Label: fmt.Sprintf("tabs (%s)", map[bool]string{true: "boxed", false: "underline"}[state.TabsBoxed])},
					{Key: "c", Label: "collapse"},
					{Key: "q", Label: "quit"},
				},
			},
		},
	}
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
		},
	}
}

// showcasePage draws the kit widgets in a 3x3 grid: spinner, badges, progress,
// collapsible, code block, diff, tool call, empty state, and panel.
func (app *App) showcasePage(colors uikit.Colors, style components.TextStyle, state State) ranch.Element {
	width := max(ranch.TerminalSize().Width-4, 12)
	cell := max((width-4)/3, 10)
	cells := []struct {
		title   string
		content ranch.Element
	}{
		{"Spinner", components.Spinner{Label: "running", Style: style}},
		{"Badges", ranch.Box{
			Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
			Children: []ranch.Element{
				components.Badge{Text: "done", Background: colors.Success, Color: colors.Background, Style: style},
				components.Badge{Text: "warn", Background: colors.Warning, Color: colors.Background, Style: style},
				components.Badge{Text: "error", Background: colors.Danger, Color: colors.Background, Style: style},
			},
		}},
		{"Progress", components.Progress{Value: 0.62, Width: max(cell-4, 8), Label: true, Style: style}},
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
	}
	rows := make([]ranch.Element, 0, 3)
	constraints := ranch.Constraints{MaxWidth: cell}
	for row := 0; row < 3; row++ {
		panels := make([]components.Panel, 0, 3)
		rowHeight := 0
		for col := 0; col < 3; col++ {
			entry := cells[row*3+col]
			panel := components.Panel{
				Title:   entry.title,
				Border:  colors.Border,
				Style:   style,
				Content: entry.content,
			}
			panels = append(panels, panel)
			rowHeight = max(rowHeight, panel.Measure(constraints).Height)
		}
		cellsRow := make([]ranch.Element, 0, 3)
		for _, panel := range panels {
			panel.Height = rowHeight
			cellsRow = append(cellsRow, ranch.Box{
				Style:    ranch.BoxStyle{Width: cell},
				Children: []ranch.Element{panel},
			})
		}
		rows = append(rows, ranch.Box{
			Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 2, Align: ranch.AlignStart},
			Children: cellsRow,
		})
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 1},
		Children: rows,
	}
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
		order = append(order, "email", "updates", "stream", "all", "density", "model")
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
			TreeSelected:    "theme-kit",
			TreeExpanded:    map[string]bool{"examples": true},
			CollapsibleOpen: true,
		}),
		theme: ranch.NewStore(0),
		focus: ranch.NewFocus("tabs", "email", "updates", "stream", "all", "density", "model"),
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
	themes := provider.Themes()
	app.names = make([]string, len(themes))
	for i, theme := range themes {
		app.names[i] = theme.Name()
	}
	return provider, app, nil
}

func main() {
	inline := flag.Bool("inline", false, "draw inline instead of on the alternate screen")
	flag.Parse()
	mode := ranch.AltRenderer
	if *inline {
		mode = ranch.InlineRenderer
	}
	provider, _, err := newApp()
	if err != nil {
		fmt.Fprintln(os.Stderr, "form-kit:", err)
		os.Exit(1)
	}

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
