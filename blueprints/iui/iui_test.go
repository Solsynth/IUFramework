package iui_test

import (
	"slices"
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestTextFieldAndSearch(t *testing.T) {
	name := ui.NewSignal("")
	q := ui.NewSignal("")
	tt := ui.NewTester(func() {
		iui.TextField(name, iui.FieldOptions{
			Label: "Pool name", Placeholder: "my-pool", Hint: "3-32 characters",
		})
		iui.SearchField(q, iui.SearchOptions{Placeholder: "Filter", Label: "Filter"})
	}, 360, 240)
	if err := tt.Focus("Pool name"); err != nil {
		t.Fatal(err)
	}
	tt.Type("data")
	if got := name.Peek(); got != "data" {
		t.Errorf("text field value = %q, want data", got)
	}
	if err := tt.Focus("Filter"); err != nil {
		t.Fatal(err)
	}
	tt.Type("abc")
	if got := q.Peek(); got != "abc" {
		t.Errorf("search value = %q, want abc", got)
	}
	if err := tt.Click("Clear search"); err != nil {
		t.Fatal(err)
	}
	if got := q.Peek(); got != "" {
		t.Errorf("cleared search = %q, want empty", got)
	}
}

func TestTabBox(t *testing.T) {
	sel := ui.NewSignal("overview")
	tt := ui.NewTester(func() {
		iui.TabBox(sel, []iui.Tab{
			{Key: "overview", Label: "Overview"},
			{Key: "settings", Label: "Settings"},
		}, iui.TabBoxOptions{Label: "Sections"})
	}, 400, 120)
	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if got := sel.Peek(); got != "settings" {
		t.Errorf("selected tab = %q, want settings", got)
	}
	sel.Set("overview")
	tt.Frame()
	// The strip follows the signal.
	if !tt.HasText("Overview") {
		t.Errorf("texts = %q", tt.Texts())
	}
}

func TestShellFlushLetsContentOwnScroll(t *testing.T) {
	tt := ui.NewTester(func() {
		iui.AppShell(iui.ShellOptions{
			Flush: true,
			Content: func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8)).Children(func() {
					ui.Box().Label("filler").Style(s.Grow(1))
				})
			},
		})
	}, 640, 480)
	filler, ok := tt.Find("filler")
	if !ok {
		t.Fatal("filler not found")
	}
	// With Flush the content fills the body instead of growing inside a
	// ScrollView, so its Growing child takes the room left below the bar.
	if filler.H < 300 {
		t.Errorf("flushed content height = %.1f, want the body's height", filler.H)
	}
}

func TestConfirmAction(t *testing.T) {
	open := ui.NewSignal(false)
	confirmed, canceled := 0, 0
	tt := ui.NewTester(func() {
		iui.Button("Delete item", iui.ButtonOptions{Kind: iui.KindDanger, OnClick: func() { open.Set(true) }})
		iui.ConfirmAction(open, iui.ConfirmOptions{
			Title: "Delete item?", Body: "This cannot be undone.",
			Action: "Delete permanently", Tone: iui.ToneDanger,
			OnConfirm: func() { confirmed++; open.Set(false) },
			OnCancel:  func() { canceled++ },
		})
	}, 480, 320)
	if err := tt.Click("Delete item"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Delete item?") {
		t.Fatalf("dialog did not open: texts = %q", tt.Texts())
	}
	if err := tt.Click("Delete permanently"); err != nil {
		t.Fatal(err)
	}
	if confirmed != 1 || canceled != 0 || open.Peek() {
		t.Errorf("confirm = %d cancel = %d open = %v", confirmed, canceled, open.Peek())
	}
	open.Set(true)
	tt.Frame()
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	if canceled != 1 || open.Peek() {
		t.Errorf("cancel = %d open = %v", canceled, open.Peek())
	}
}

func TestStatusNotice(t *testing.T) {
	items := ui.NewSignalFunc([]iui.Notice{{ID: "saved", Message: "Settings saved", Tone: iui.ToneSuccess}}, slices.Equal)
	got := ""
	tt := ui.NewTester(func() {
		iui.StatusNotice(items, func(id string) {
			got = id
			items.Set([]iui.Notice{})
		})
	}, 480, 320)
	if !tt.HasText("Settings saved") {
		t.Fatalf("notice missing: %q", tt.Texts())
	}
	if err := tt.Click("Dismiss"); err != nil {
		t.Fatal(err)
	}
	if got != "saved" {
		t.Errorf("dismissed %q, want saved", got)
	}
}

func TestCopyButton(t *testing.T) {
	tt := ui.NewTester(func() {
		iui.CopyButton("sk-1234", iui.CopyOptions{Label: "Copy API key", CopiedLabel: "API key copied"})
	}, 320, 120)
	if err := tt.Click("Copy API key"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := tt.Clipboard(); got != "sk-1234" {
		t.Errorf("clipboard = %q, want sk-1234", got)
	}
	if !tt.HasText("API key copied") {
		t.Errorf("confirmation label missing: %q", tt.Texts())
	}
	tt.Advance(2100 * time.Millisecond)
	if !tt.HasText("Copy API key") {
		t.Errorf("label did not reset: %q", tt.Texts())
	}
}

func TestThemeAndLocale(t *testing.T) {
	dark := ui.NewSignal(false)
	locale := ui.NewSignal("en")
	tt := ui.NewTester(func() {
		iui.ThemeToggle(dark)
		iui.LocaleSwitch(locale, []iui.LocaleOption{
			{Value: "en", Label: "English"},
			{Value: "zh", Label: "中文"},
		}, iui.LocaleOptions{Label: "Language"})
	}, 400, 160)
	if err := tt.Click("Switch to dark theme"); err != nil {
		t.Fatal(err)
	}
	if !dark.Peek() {
		t.Error("theme did not toggle")
	}
	if err := tt.Click("Language"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("中文"); err != nil {
		t.Fatal(err)
	}
	if got := locale.Peek(); got != "zh" {
		t.Errorf("locale = %q, want zh", got)
	}
}

func TestAccountMenuAndSideNav(t *testing.T) {
	account := ui.NewSignal(&iui.Account{Name: "Ada Lovelace", Handle: "ada"})
	signedOut := false
	selected := ""
	collapsed := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		iui.AccountMenu(account, []iui.AccountMenuItem{{Label: "Profile", Tone: iui.ToneNeutral}}, iui.AccountMenuOptions{
			OnSignOut: func() { signedOut = true; account.Set(nil) },
			OnSignIn:  func() { account.Set(&iui.Account{Name: "Ada Lovelace", Handle: "ada"}) },
		})
		iui.SideNav([]iui.SideNavItem{
			{Key: "home", Label: "Home", Icon: iui.PlugIcon},
			{Key: "settings", Label: "Settings", Icon: iui.PlugIcon},
		}, func(it iui.SideNavItem) { selected = it.Key }, iui.SideNavOptions{Collapsed: collapsed})
	}, 400, 360)
	if err := tt.Click("Ada Lovelace"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Sign out"); err != nil {
		t.Fatal(err)
	}
	if !signedOut {
		t.Error("sign out did not run")
	}
	if err := tt.Click("Sign in"); err != nil {
		t.Fatal(err)
	}
	if account.Peek() == nil {
		t.Error("sign in did not restore the account")
	}
	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if selected != "settings" {
		t.Errorf("side nav selection = %q, want settings", selected)
	}
}

func TestReadingComponents(t *testing.T) {
	tt := ui.NewTester(func() {
		iui.ConsolePanel(iui.PanelOptions{
			Title: "Storage pools", Note: "3 pools",
			Description: "Allocated volumes on this node.",
		}, func() {
			iui.LoadingSkeleton(iui.SkeletonOptions{Variant: iui.SkeletonRows, Rows: 2})
		})
		iui.EmptyState(iui.EmptyStateOptions{Title: "No pools yet", Body: "Create one to get started."})
		iui.MarkdownContent("# Hello\n\nRead the **guide**.")
	}, 480, 520)
	for _, want := range []string{"Storage pools", "3 pools", "No pools yet", "Hello", "guide"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q: texts = %q", want, tt.Texts())
		}
	}
}

func TestPasswordField(t *testing.T) {
	pass := ui.NewSignal("")
	tt := ui.NewTester(func() {
		iui.TextField(pass, iui.FieldOptions{
			Label:    "Password",
			Password: true,
		})
	}, 360, 120)
	if err := tt.Focus("Password"); err != nil {
		t.Fatal(err)
	}
	tt.Type("hunter2")
	if got := pass.Peek(); got != "hunter2" {
		t.Fatalf("password value = %q, want hunter2", got)
	}
	if tt.HasText("hunter2") {
		t.Fatalf("password field leaked plaintext in texts: %q", tt.Texts())
	}
	if !tt.HasText("•••••••") {
		t.Fatalf("password field missing masked glyphs: %q", tt.Texts())
	}
}
