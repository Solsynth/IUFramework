package main

import (
	"fmt"
	"strings"
	"time"

	"src.solsynth.dev/islandui/iuf/blueprints/iui"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func rowWrap(children func()) ui.Element {
	return ui.Row().Style(s.Of(
		s.Direction(s.Horizontal), s.Wrap(true), s.Gap(10), s.Align(s.Center),
	)).Children(children)
}

func (g *gallery) countText(prefix string) ui.Element {
	return ui.Text(func() string {
		return fmt.Sprintf("%s: %d", prefix, g.clicks.Get())
	}).Style(iui.MonoStyle)
}

var (
	pageMotion = ui.Animate(&ui.Transition{
		Animation:    ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOutCubic},
		Opacity:      true,
		Pose:         true,
		ExitDuration: 120 * time.Millisecond,
		ExitEase:     ui.EaseInCubic,
	})
	tabMotion = ui.Animate(&ui.Transition{
		Animation:    ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOutCubic},
		Opacity:      true,
		Pose:         true,
		ExitDuration: 120 * time.Millisecond,
		ExitEase:     ui.EaseInCubic,
	})
	pageStack = s.Of(
		s.Width(s.Fill), s.Gap(20), s.Align(s.Start),
		pageMotion, s.Enter(s.Opacity(0), s.Y(6)), s.Exit(s.Opacity(0), s.Y(-4)),
	)
	monoValue = s.Of(iui.MonoStyle, s.FontSize(11))
)

func (g *gallery) overviewPage() {
	ui.Column().Style(pageStack).Children(func() {
		iui.PageHeader(iui.PageHeaderOptions{
			Title:       "IslandUI blueprint",
			Eyebrow:     "Blueprints / iui",
			Description: "Styled console components built only on ui's headless elements, following the IslandUI guideline.",
			Actions: func() {
				iui.ButtonPrimary("Run action", iui.ButtonOptions{
					OnClick: func() { g.clicks.Set(g.clicks.Peek() + 1) },
				})
				iui.Button("Secondary", iui.ButtonOptions{
					OnClick: func() { g.addNotice(iui.ToneInfo, "Secondary action ran") },
				})
			},
		})
		g.countText("Actions pressed")

		iui.ConsolePanel(iui.PanelOptions{
			Title:       "Identity and status",
			Description: "BrandLockup, AppMark, UserAvatar, Chip, Note and IconTile.",
			Icon:        pages[0].Icon,
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
				rowWrap(func() {
					iui.BrandLockup(iui.BrandLockupOptions{Name: "Solar Network", Tagline: "console"})
					iui.AppMark(iui.AppMarkOptions{Name: "Storage Grid"})
					iui.AppMark(iui.AppMarkOptions{Name: "Storage Grid", Shape: iui.MarkSquare})
					iui.AppMark(iui.AppMarkOptions{Name: "Storage Grid", Shape: iui.MarkRound})
				})
				rowWrap(func() {
					iui.UserAvatar("Ada Lovelace", nil, iui.AvatarOptions{Size: iui.AvatarXs})
					iui.UserAvatar("Ada Lovelace", nil, iui.AvatarOptions{Size: iui.AvatarSm})
					iui.UserAvatar("Ada Lovelace", nil, iui.AvatarOptions{Size: iui.AvatarMd})
					iui.UserAvatar("Ada Lovelace", nil, iui.AvatarOptions{Size: iui.AvatarLg})
					iui.UserAvatar("Ada Lovelace", nil, iui.AvatarOptions{Size: iui.AvatarMd, Square: true})
					iui.Chip("Beta")
					iui.Chip("3 pools")
				})
				rowWrap(func() {
					iui.Note(iui.ToneNeutral, "Neutral note")
					iui.Note(iui.TonePrimary, "Primary note")
					iui.Note(iui.ToneSuccess, "Success note")
					iui.Note(iui.ToneWarning, "Warning note")
					iui.Note(iui.ToneDanger, "Danger note")
					iui.Note(iui.ToneInfo, "Info note")
				})
				rowWrap(func() {
					iui.IconTile(iui.PlugIcon, iui.ToneNeutral)
					iui.IconTile(iui.PlugIcon, iui.TonePrimary)
					iui.IconTile(iui.CheckIcon, iui.ToneSuccess)
					iui.IconTile(iui.WarningIcon, iui.ToneWarning)
					iui.IconTile(iui.WarningIcon, iui.ToneDanger)
					iui.IconTile(iui.SearchIcon, iui.ToneInfo)
				})
			})
		})

		iui.ConsolePanel(iui.PanelOptions{
			Title:       "At a glance",
			Description: "Buttons, copy controls, theme toggle and language picker.",
			Icon:        pages[1].Icon,
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				rowWrap(func() {
					iui.ButtonPrimary("Primary", iui.ButtonOptions{OnClick: func() { g.clicks.Set(g.clicks.Peek() + 1) }})
					iui.Button("Neutral", iui.ButtonOptions{OnClick: func() { g.addNotice(iui.ToneInfo, "Neutral button") }})
					iui.ButtonDanger("Danger", iui.ButtonOptions{OnClick: func() { g.addNotice(iui.ToneDanger, "Danger button") }})
					iui.ButtonQuiet("Quiet", iui.ButtonOptions{OnClick: func() { g.addNotice(iui.ToneInfo, "Quiet button") }})
					iui.IconButton("Refresh data", iui.SearchIcon, iui.ButtonOptions{OnClick: func() { g.addNotice(iui.ToneInfo, "Refreshed") }})
					iui.CopyButton("https://islandui.example/invite", iui.CopyOptions{Label: "Copy invite link"})
				})
				rowWrap(func() {
					iui.ThemeToggle(g.dark)
					iui.LocaleSwitch(g.locale, []iui.LocaleOption{
						{Value: "en", Label: "English"},
						{Value: "zh", Label: "简体中文"},
						{Value: "ja", Label: "日本語"},
					}, iui.LocaleOptions{Label: "Language"})
				})
			})
		})
	})
}

func (g *gallery) actionsPage() {
	ui.Column().Style(pageStack).Children(func() {
		iui.PageHeader(iui.PageHeaderOptions{
			Title:       "Actions",
			Description: "Button kinds and sizes, icon buttons, copy chips, notes and icon tiles.",
		})
		g.countText("Actions pressed")

		iui.ConsolePanel(iui.PanelOptions{Title: "Button kinds", Icon: pages[1].Icon}, func() {
			rowWrap(func() {
				iui.Button("Neutral", iui.ButtonOptions{OnClick: func() { g.clicks.Set(g.clicks.Peek() + 1) }})
				iui.ButtonPrimary("Primary", iui.ButtonOptions{OnClick: func() { g.clicks.Set(g.clicks.Peek() + 1) }})
				iui.ButtonDanger("Danger", iui.ButtonOptions{OnClick: func() { g.clicks.Set(g.clicks.Peek() + 1) }})
				iui.ButtonQuiet("Quiet", iui.ButtonOptions{OnClick: func() { g.clicks.Set(g.clicks.Peek() + 1) }})
				iui.Button("Ghost", iui.ButtonOptions{Kind: iui.KindGhost, OnClick: func() { g.clicks.Set(g.clicks.Peek() + 1) }})
				iui.Button("Outline", iui.ButtonOptions{Kind: iui.KindOutline, OnClick: func() { g.clicks.Set(g.clicks.Peek() + 1) }})
				iui.Button("Disabled", iui.ButtonOptions{Disabled: true})
			})
		})

		iui.ConsolePanel(iui.PanelOptions{Title: "Sizes and icon buttons", Icon: pages[1].Icon}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				rowWrap(func() {
					iui.ButtonPrimary("Medium", iui.ButtonOptions{OnClick: func() { g.clicks.Set(g.clicks.Peek() + 1) }})
					iui.ButtonPrimary("Small", iui.ButtonOptions{Size: iui.SizeSmall, OnClick: func() { g.clicks.Set(g.clicks.Peek() + 1) }})
					iui.ButtonPrimary("XSmall", iui.ButtonOptions{Size: iui.SizeXSmall, OnClick: func() { g.clicks.Set(g.clicks.Peek() + 1) }})
				})
				rowWrap(func() {
					iui.IconButton("Search", iui.SearchIcon, iui.ButtonOptions{OnClick: func() { g.addNotice(iui.ToneInfo, "Search") }})
					iui.IconButton("Copy", iui.CopyIcon, iui.ButtonOptions{Kind: iui.KindPrimary, OnClick: func() { g.addNotice(iui.ToneSuccess, "Copied") }})
					iui.IconButton("Close", iui.CloseIcon, iui.ButtonOptions{Kind: iui.KindQuiet, Size: iui.SizeSmall, OnClick: func() { g.addNotice(iui.ToneNeutral, "Closed") }})
					iui.IconButton("Warning", iui.WarningIcon, iui.ButtonOptions{Kind: iui.KindDanger, Disabled: true})
				})
			})
		})

		iui.ConsolePanel(iui.PanelOptions{Title: "Copy and selection", Icon: iui.CopyIcon}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				rowWrap(func() {
					iui.CopyButton("https://islandui.example/docs", iui.CopyOptions{Label: "Copy docs link"})
					iui.CopyButton("sk_live_424242424242", iui.CopyOptions{Label: "Copy API key", CopiedLabel: "API key copied"})
					iui.Chip("Capsule")
					iui.Chip("Status")
				})
				rowWrap(func() {
					iui.Note(iui.ToneInfo, "Copy writes to the system clipboard and resets itself.")
					iui.Note(iui.ToneSuccess, "Changes saved")
				})
			})
		})
	})
}

func (g *gallery) fieldsPage() {
	ui.Column().Style(pageStack).Children(func() {
		iui.PageHeader(iui.PageHeaderOptions{
			Title:       "Fields",
			Description: "Floating-label text fields, text areas and the capsule search field.",
		})

		iui.ConsolePanel(iui.PanelOptions{Title: "Search", Icon: iui.SearchIcon}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				iui.SearchField(g.query, iui.SearchOptions{
					Placeholder: "Filter components", Label: "Filter components",
				})
				rowWrap(func() {
					ui.For(func() []string {
						names := []string{
							"Button", "IconButton", "TextField", "TextArea", "SearchField",
							"CopyButton", "TabBox", "ConsolePanel", "PageHeader", "StatusNotice",
							"ConfirmAction", "LoadingSkeleton", "MarkdownContent", "SideNav",
						}
						q := strings.ToLower(g.query.Get())
						if q == "" {
							return names
						}
						out := make([]string, 0, len(names))
						for _, n := range names {
							if strings.Contains(strings.ToLower(n), q) {
								out = append(out, n)
							}
						}
						return out
					}, func(n string) string { return n }, func(n string) {
						iui.Chip(n)
					})
				})
			})
		})

		iui.ConsolePanel(iui.PanelOptions{Title: "Profile fields", Icon: pages[2].Icon}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(12), s.MaxWidth(480)).Children(func() {
				iui.TextField(g.name, iui.FieldOptions{
					Label: "Display name", Placeholder: "Ada Lovelace",
					Hint: "Shown in the account menu",
				})
				ui.Text(func() string { return "Value: " + g.name.Get() }).Style(monoValue)
				iui.TextField(g.email, iui.FieldOptions{
					Label: "Email", Placeholder: "ada@example.com",
					Size: iui.FieldSmall, Hint: "We send receipts here", HintTone: iui.ToneWarning,
				})
				iui.TextField(ui.NewSignal(""), iui.FieldOptions{
					Label: "API token", Placeholder: "sk_live_…",
					Hint: "Token is invalid", Invalid: true, Size: iui.FieldXSmall,
				})
				iui.TextField(ui.NewSignal("read only"), iui.FieldOptions{
					Label: "Pool ID", Disabled: true,
				})
			})
		})

		iui.ConsolePanel(iui.PanelOptions{Title: "Text area", Icon: pages[2].Icon}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(12), s.MaxWidth(480)).Children(func() {
				iui.TextArea(g.bio, iui.FieldOptions{
					Label: "About you", Placeholder: "A sentence about yourself",
					Hint: "Markdown is welcome",
				})
				ui.Text(func() string {
					if g.bio.Get() == "" {
						return "Bio is empty"
					}
					return fmt.Sprintf("%d characters", len(g.bio.Get()))
				}).Style(monoValue)
			})
		})

	})
}

func (g *gallery) navigationPage() {
	ui.Column().Style(pageStack).Children(func() {
		iui.PageHeader(iui.PageHeaderOptions{
			Title:       "Navigation",
			Description: "The boxed tab strip, account menu, language picker and theme toggle.",
		})

		iui.ConsolePanel(iui.PanelOptions{Title: "Tabs", Icon: pages[3].Icon}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				iui.TabBox(g.tab, []iui.Tab{
					{Key: "overview", Label: "Overview"},
					{Key: "activity", Label: "Activity"},
					{Key: "settings", Label: "Settings"},
				}, iui.TabBoxOptions{Label: "Sections"})
				ui.DynamicOn(g.tab.Get, func(tab string) {
					ui.Box().Style(s.Of(
						s.Width(s.Fill), tabMotion,
						s.Enter(s.Opacity(0), s.Y(6)), s.Exit(s.Opacity(0), s.Y(-4)),
					)).Children(func() {
						switch tab {
						case "activity":
							iui.Note(iui.ToneInfo, "Activity: 12 events in the last hour.")
						case "settings":
							iui.Note(iui.ToneWarning, "Settings changes apply on the next deploy.")
						default:
							iui.Note(iui.ToneSuccess, "Overview: all systems operational.")
						}
					})
				})
			})
		})

		iui.ConsolePanel(iui.PanelOptions{Title: "Controls", Icon: pages[3].Icon}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				rowWrap(func() {
					iui.ThemeToggle(g.dark)
					iui.LocaleSwitch(g.locale, []iui.LocaleOption{
						{Value: "en", Label: "English"},
						{Value: "zh", Label: "简体中文"},
						{Value: "ja", Label: "日本語"},
					}, iui.LocaleOptions{Label: "Language"})
					g.accountMenu()
				})
				ui.Text(func() string { return "Selected locale: " + g.locale.Get() }).Style(monoValue)
				ui.Text(func() string {
					if g.dark.Get() {
						return "Theme: dark"
					}
					return "Theme: light"
				}).Style(monoValue)
			})
		})
	})
}

func (g *gallery) panelsPage() {
	ui.Column().Style(pageStack).Children(func() {
		iui.PageHeader(iui.PageHeaderOptions{
			Title:       "Panels",
			Description: "Console panels, skeleton loaders, empty states and page footers.",
		})

		iui.ConsolePanel(iui.PanelOptions{
			Title:       "Storage pools",
			Description: "Two nodes are attached to this realm.",
			Note:        "3 active",
			Icon:        iui.PlugIcon,
			Header: func() {
				iui.ButtonQuiet("Refresh pools", iui.ButtonOptions{
					OnClick: func() { g.addNotice(iui.ToneInfo, "Pools refreshed") },
				})
			},
			Footer: func() {
				iui.Chip("Last checked just now")
			},
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
				for _, r := range []struct {
					name  string
					state string
				}{{"media", "online"}, {"backups", "degraded"}, {"scratch", "online"}} {
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
						ui.Text(r.name).Style(iui.BodyStyle, s.FontWeight(s.Semibold))
						iui.Chip(r.state)
					})
				}
			})
		})

		iui.ConsolePanel(iui.PanelOptions{
			Title: "Loading columns", Description: "SkeletonColumns",
			Icon: pages[4].Icon,
		}, func() {
			iui.LoadingSkeleton(iui.SkeletonOptions{
				Variant: iui.SkeletonColumns, Rows: 4, Columns: []float32{2, 3, 2},
			})
		})
		iui.ConsolePanel(iui.PanelOptions{
			Title: "Loading rows", Description: "SkeletonRows",
			Icon: pages[4].Icon,
		}, func() {
			iui.LoadingSkeleton(iui.SkeletonOptions{Variant: iui.SkeletonRows, Rows: 4})
		})
		iui.ConsolePanel(iui.PanelOptions{
			Title: "Loading feed", Description: "SkeletonFeed",
			Icon: pages[4].Icon,
		}, func() {
			iui.LoadingSkeleton(iui.SkeletonOptions{Variant: iui.SkeletonFeed, Rows: 2, Compact: true})
		})

		iui.ConsolePanel(iui.PanelOptions{Title: "Empty state", Flush: true, Icon: pages[4].Icon}, func() {
			iui.EmptyState(iui.EmptyStateOptions{
				Icon:  iui.PlugIcon,
				Title: "No storage pools yet",
				Body:  "Create a pool to start storing volumes on this realm.",
				Action: func() {
					iui.ButtonPrimary("Create pool", iui.ButtonOptions{
						OnClick: func() { g.addNotice(iui.ToneSuccess, "Pool created") },
					})
				},
			})
		})

		iui.PageFooter("© 2026 IslandUI blueprint", func() {
			iui.ButtonQuiet("Documentation", iui.ButtonOptions{
				OnClick: func() { g.addNotice(iui.ToneInfo, "Documentation opened") },
			})
			iui.ButtonQuiet("Changelog", iui.ButtonOptions{
				OnClick: func() { g.addNotice(iui.ToneInfo, "Changelog opened") },
			})
		})
	})
}

func (g *gallery) feedbackPage() {
	ui.Column().Style(pageStack).Children(func() {
		iui.PageHeader(iui.PageHeaderOptions{
			Title:       "Feedback",
			Description: "Floating status notices, inline notes and destructive confirmation.",
		})

		iui.ConsolePanel(iui.PanelOptions{Title: "Confirmation", Icon: iui.WarningIcon}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				iui.ButtonDanger("Delete pool", iui.ButtonOptions{
					OnClick: func() { g.confirmOpen.Set(true) },
				})
				ui.Text(func() string { return "Result: " + g.confirmResult.Get() }).Style(monoValue)
			})
		})

		iui.ConsolePanel(iui.PanelOptions{Title: "Status notices", Icon: pages[5].Icon}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				rowWrap(func() {
					iui.ButtonPrimary("Show success notice", iui.ButtonOptions{
						OnClick: func() { g.addNotice(iui.ToneSuccess, "Settings saved") },
					})
					iui.Button("Show warning notice", iui.ButtonOptions{
						OnClick: func() { g.addNotice(iui.ToneWarning, "Pool usage is above 80%") },
					})
					iui.ButtonDanger("Show error notice", iui.ButtonOptions{
						OnClick: func() { g.addNotice(iui.ToneDanger, "Connection to node-2 was lost") },
					})
					iui.ButtonQuiet("Clear notices", iui.ButtonOptions{
						OnClick: func() { g.notices.Set([]iui.Notice{}) },
					})
				})
				ui.Text(func() string {
					return fmt.Sprintf("%d active notice(s)", len(g.notices.Get()))
				}).Style(monoValue)
			})
		})

		iui.ConsolePanel(iui.PanelOptions{Title: "Inline notes", Icon: iui.CheckIcon}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				iui.Note(iui.ToneNeutral, "Neutral: no changes were made.")
				iui.Note(iui.TonePrimary, "Primary: a new version is available.")
				iui.Note(iui.ToneSuccess, "Success: the pool is healthy.")
				iui.Note(iui.ToneWarning, "Warning: backups are behind by one hour.")
				iui.Note(iui.ToneDanger, "Danger: this action cannot be undone.")
				iui.Note(iui.ToneInfo, "Info: 12 volumes are mounted.")
			})
		})

	})
}

var markdownSample = "# Release notes\n\n" +
	"The **IslandUI blueprint** builds console components on `ui`'s headless bases.\n\n" +
	"## Highlights\n\n" +
	"- Floating-label text fields and capsule search\n" +
	"- A boxed tab strip on the headless `TabsBase`\n" +
	"- Confirmation dialogs and status notices\n\n" +
	"> Every component chooses the look; `ui` owns behaviour, layout and accessibility.\n\n" +
	"## Usage\n\n" +
	"```go\n" +
	"iui.PageHeader(iui.PageHeaderOptions{Title: \"Storage\", Description: \"Pools and volumes\"})\n" +
	"iui.ButtonPrimary(\"Create pool\")\n" +
	"```\n\n" +
	"| Component | Base |\n" +
	"| --- | --- |\n" +
	"| TextField | TextInputBase |\n" +
	"| TabBox | TabsBase |\n" +
	"| ConfirmAction | DialogBase |\n\n" +
	"See the table for the headless base behind each styled piece.\n"

func (g *gallery) readingPage() {
	ui.Column().Style(pageStack).Children(func() {
		iui.PageHeader(iui.PageHeaderOptions{
			Title:       "Reading",
			Description: "MarkdownContent and its IslandUI reading surface.",
		})
		iui.ConsolePanel(iui.PanelOptions{
			Title:       "Release notes",
			Description: "Rendered by MarkdownContent",
			Icon:        pages[6].Icon,
			Header: func() {
				iui.CopyButton(markdownSample, iui.CopyOptions{Label: "Copy Markdown"})
			},
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.MaxWidth(720), s.Align(s.Start)).Children(func() {
				iui.MarkdownContent(markdownSample)
			})
		})
	})
}
