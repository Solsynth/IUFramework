package iui

import (
	"embed"
	"fmt"

	"src.solsynth.dev/islandui/iuf/ui"
)

// The blueprint's glyphs are Google Material Symbols (Outlined), at the
// library's 24px optical size. They draw in the text color, as ui.Icon
// recolors every shape, so a component's TextColor styles them too.
//
// Source: https://fonts.google.com/icons (Apache License 2.0, see
// material/LICENSE).

//go:embed material/*.svg
var materialIcons embed.FS

func materialIcon(name string) *ui.SVG {
	data, err := materialIcons.ReadFile("material/" + name + ".svg")
	if err != nil {
		panic(fmt.Sprintf("iui: material icon %q: %v", name, err))
	}
	return ui.MustParseSVG(data)
}

var (
	SearchIcon  = materialIcon("search")
	CloseIcon   = materialIcon("close")
	CopyIcon    = materialIcon("content_copy")
	CheckIcon   = materialIcon("check")
	SunIcon     = materialIcon("light_mode")
	MoonIcon    = materialIcon("dark_mode")
	UserIcon    = materialIcon("person")
	PlugIcon    = materialIcon("extension")
	WarningIcon = materialIcon("warning")
	ChevronIcon = materialIcon("expand_more")

	// Feed and action glyphs.
	ReplyIcon    = materialIcon("chat_bubble")
	BoostIcon    = materialIcon("repeat")
	UpvoteIcon   = materialIcon("arrow_upward")
	ViewIcon     = materialIcon("visibility")
	RefreshIcon  = materialIcon("refresh")
	ExternalIcon = materialIcon("open_in_new")

	// Navigation and feed glyphs of the Solian desktop frame.
	GridIcon         = materialIcon("grid_view")
	CompassIcon      = materialIcon("explore")
	ChatListIcon     = materialIcon("chat")
	UsersIcon        = materialIcon("group")
	WalletIcon       = materialIcon("account_balance_wallet")
	ToolsIcon        = materialIcon("build")
	MenuIcon         = materialIcon("menu")
	MoreVerticalIcon = materialIcon("more_vert")
	MoreHorizIcon    = materialIcon("more_horiz")
	SlidersIcon      = materialIcon("tune")
	TagIcon          = materialIcon("sell")
	CategoryIcon     = materialIcon("category")
	HighlightIcon    = materialIcon("highlight")
	ConstructionIcon = materialIcon("construction")
	ArrowBackIcon    = materialIcon("arrow_back")
	ShuffleIcon      = materialIcon("shuffle")
	EditIcon         = materialIcon("edit")
	SmilePlusIcon    = materialIcon("add_reaction")
	PartyIcon        = materialIcon("celebration")
	ChevronLeftIcon  = materialIcon("chevron_left")
	ChevronRightIcon = materialIcon("chevron_right")
	FilterIcon       = materialIcon("filter_alt")

	// Media viewer glyphs.
	ZoomInIcon      = materialIcon("zoom_in")
	ZoomOutIcon     = materialIcon("zoom_out")
	RotateLeftIcon  = materialIcon("rotate_left")
	RotateRightIcon = materialIcon("rotate_right")
	ResetIcon       = materialIcon("restart_alt")

	// Timeline activity and discovery glyphs.
	PublicIcon        = materialIcon("public")
	AccountCircleIcon = materialIcon("account_circle")
	AutoStoriesIcon   = materialIcon("auto_stories")
	SportsEsportsIcon = materialIcon("sports_esports")
	MusicNoteIcon     = materialIcon("music_note")
	FitnessCenterIcon = materialIcon("fitness_center")
	CodeIcon          = materialIcon("code")
	BugReportIcon     = materialIcon("bug_report")
	BrushIcon         = materialIcon("brush")
	ChecklistIcon     = materialIcon("checklist")
	RocketLaunchIcon  = materialIcon("rocket_launch")
	MenuBookIcon      = materialIcon("menu_book")
	MovieIcon         = materialIcon("movie")
	TaskAltIcon       = materialIcon("task_alt")
	PodcastsIcon      = materialIcon("podcasts")
	StarIcon          = materialIcon("star")
	FavoriteIcon      = materialIcon("favorite")
	BookmarkAddedIcon = materialIcon("bookmark_added")
	BookmarkIcon      = materialIcon("bookmark")
	GroupAddIcon      = materialIcon("group_add")
	BadgeIcon         = materialIcon("badge")
	BoltIcon          = materialIcon("bolt")
	PlayCircleIcon    = materialIcon("play_circle")
	CheckCircleIcon   = materialIcon("check_circle")
	PauseCircleIcon   = materialIcon("pause_circle")
	CancelIcon        = materialIcon("cancel")
	LiveTvIcon        = materialIcon("live_tv")
	RateReviewIcon    = materialIcon("rate_review")
	HeartBrokenIcon   = materialIcon("heart_broken")
	LightbulbIcon     = materialIcon("lightbulb")
	QuestionMarkIcon  = materialIcon("question_mark")
)
