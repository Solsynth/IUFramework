package iui

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// The blueprint's icons are Google Material Symbols (Outlined), drawn from
// the font instead of per-icon SVGs: material/MaterialSymbolsOutlined.ttf
// for the outlined form and material/MaterialSymbolsOutlinedFilled.ttf for
// FILL 1, at the library's 24px optical size and 400 weight. The glyphs
// are the codepoints in material/codepoints. They draw in the text color,
// as text does, so a component's TextColor styles them too. Production
// builds of iuf build shake the fonts down to the icons the app uses.
//
// Source: https://fonts.google.com/icons (Apache License 2.0, see
// material/LICENSE). To add an icon, add its name and codepoint to
// material/codepoints and declare its Icon below.

const (
	iconFontFamily       = "Material Symbols Outlined"
	iconFontFilledFamily = "Material Symbols Outlined Filled"
)

//go:embed material/MaterialSymbolsOutlined.ttf
var iconFontData []byte

//go:embed material/MaterialSymbolsOutlinedFilled.ttf
var iconFontFilledData []byte

//go:embed material/codepoints
var iconCodepointsFile string

var iconCodepoints = func() map[string]rune {
	if err := ui.RegisterFont(iconFontData, iconFontFamily); err != nil {
		panic("iui: icon font: " + err.Error())
	}
	if err := ui.RegisterFont(iconFontFilledData, iconFontFilledFamily); err != nil {
		panic("iui: filled icon font: " + err.Error())
	}
	m := make(map[string]rune, 160)
	for line := range strings.SplitSeq(strings.TrimSpace(iconCodepointsFile), "\n") {
		name, hex, ok := strings.Cut(line, " ")
		if !ok {
			panic(fmt.Sprintf("iui: material codepoints: malformed line %q", line))
		}
		cp, err := strconv.ParseUint(hex, 16, 32)
		if err != nil {
			panic(fmt.Sprintf("iui: material codepoints: %q: %v", line, err))
		}
		m[name] = rune(cp)
	}
	return m
}()

// Icon is one glyph of the blueprint's Material Symbols font, outlined or
// filled, or an SVG icon wrapped by SVGIcon. The zero Icon shows no icon.
type Icon struct {
	svg    *ui.SVG
	glyph  rune
	filled bool
}

// SVGIcon wraps an SVG as an Icon, for a component taking an icon the
// blueprint's font does not hold. Parse the SVG once, outside the view.
func SVGIcon(svg *ui.SVG) Icon { return Icon{svg: svg} }

// empty reports whether ic shows no icon.
func (ic Icon) empty() bool { return ic.svg == nil && ic.glyph == 0 }

// Empty reports whether ic draws no glyph.
func (ic Icon) Empty() bool { return ic.empty() }

func (ic Icon) family() string {
	if ic.filled {
		return iconFontFilledFamily
	}
	return iconFontFamily
}

// Element returns the element drawing ic at size, inheriting the text color
// of what contains it, as ui.Icon does for an SVG.
func (ic Icon) Element(size float32) ui.Element {
	if ic.svg != nil {
		return ui.Icon(ic.svg).Style(s.Width(size), s.Height(size))
	}
	el := ui.Text(string(ic.glyph)).Style(s.Of(
		s.Font(ic.family()), s.FontSize(size), s.FixedLineHeight(size),
		s.Width(size), s.Height(size), s.NoWrap(true),
	))
	return el.AccessHidden(true)
}

// iconFunc returns the element drawing the Icon get returns, following it
// as it changes, for glyphs that swap while the window runs.
func iconFunc(get func() Icon, size float32) ui.Element {
	el := ui.Text(func() string { return string(get().glyph) }).Style(s.Of(
		s.FontSize(size), s.FixedLineHeight(size), s.Width(size), s.Height(size),
		s.NoWrap(true),
		s.Dynamic(func() s.Attr { return s.Font(get().family()) }),
	))
	return el.AccessHidden(true)
}

func materialIcon(name string) Icon {
	filled := strings.HasSuffix(name, "_fill")
	base := strings.TrimSuffix(name, "_fill")
	cp, ok := iconCodepoints[base]
	if !ok {
		panic(fmt.Sprintf("iui: material icon %q: no codepoint", name))
	}
	return Icon{glyph: cp, filled: filled}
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

	// Auth and security glyphs.
	LoginIcon         = materialIcon("login")
	LogoutIcon        = materialIcon("logout")
	PersonAddIcon     = materialIcon("person_add")
	LockIcon          = materialIcon("lock")
	PasswordIcon      = materialIcon("password")
	MailIcon          = materialIcon("mail")
	TimerIcon         = materialIcon("timer")
	KeyIcon           = materialIcon("key")
	KeyOffIcon        = materialIcon("key_off")
	QRCodeIcon        = materialIcon("qr_code_2")
	FingerprintIcon   = materialIcon("fingerprint")
	GlobeIcon         = materialIcon("travel_explore")
	SwapHorizIcon     = materialIcon("swap_horiz")
	ErrorIcon         = materialIcon("error")
	VisibilityOffIcon = materialIcon("visibility_off")
	DescriptionIcon   = materialIcon("description")

	// Account hub glyphs.
	SettingsIcon         = materialIcon("settings")
	ManageAccountsIcon   = materialIcon("manage_accounts")
	InfoIcon             = materialIcon("info")
	WorkspacePremiumIcon = materialIcon("workspace_premium")
	TrendingUpIcon       = materialIcon("trending_up")
	StorefrontIcon       = materialIcon("storefront")
	KeyboardArrowUpIcon  = materialIcon("keyboard_arrow_up")
	MoodIcon             = materialIcon("mood")
	VerifiedIcon         = materialIcon("verified")
	KidStarIcon          = materialIcon("kid_star")
	SmartToyIcon         = materialIcon("smart_toy")
	AccountBalanceIcon   = materialIcon("account_balance")

	// Filled badge and mark glyphs (Material Symbols fill=1).
	VerifiedFillIcon         = materialIcon("verified_fill")
	KidStarFillIcon          = materialIcon("kid_star_fill")
	SmartToyFillIcon         = materialIcon("smart_toy_fill")
	AccountBalanceFillIcon   = materialIcon("account_balance_fill")
	BuildCircleFillIcon      = materialIcon("build_circle_fill")
	PaletteFillIcon          = materialIcon("palette_fill")
	MasksFillIcon            = materialIcon("masks_fill")
	FavoriteFillIcon         = materialIcon("favorite_fill")
	StarFillIcon             = materialIcon("star_fill")
	WorkspacePremiumFillIcon = materialIcon("workspace_premium_fill")

	// Timeline activity and discovery glyphs.
	PublicIcon               = materialIcon("public")
	AccountCircleIcon        = materialIcon("account_circle")
	AutoStoriesIcon          = materialIcon("auto_stories")
	SportsEsportsIcon        = materialIcon("sports_esports")
	MusicNoteIcon            = materialIcon("music_note")
	FitnessCenterIcon        = materialIcon("fitness_center")
	CodeIcon                 = materialIcon("code")
	BugReportIcon            = materialIcon("bug_report")
	BrushIcon                = materialIcon("brush")
	ChecklistIcon            = materialIcon("checklist")
	FolderIcon               = materialIcon("folder")
	RocketLaunchIcon         = materialIcon("rocket_launch")
	MenuBookIcon             = materialIcon("menu_book")
	MovieIcon                = materialIcon("movie")
	TaskAltIcon              = materialIcon("task_alt")
	PodcastsIcon             = materialIcon("podcasts")
	StarIcon                 = materialIcon("star")
	FavoriteIcon             = materialIcon("favorite")
	BookmarkAddedIcon        = materialIcon("bookmark_added")
	BookmarkIcon             = materialIcon("bookmark")
	GroupAddIcon             = materialIcon("group_add")
	BadgeIcon                = materialIcon("badge")
	BoltIcon                 = materialIcon("bolt")
	PlayCircleIcon           = materialIcon("play_circle")
	PauseIcon                = materialIcon("pause")
	CheckCircleIcon          = materialIcon("check_circle")
	RadioButtonCheckedIcon   = materialIcon("radio_button_checked")
	RadioButtonUncheckedIcon = materialIcon("radio_button_unchecked")
	PauseCircleIcon          = materialIcon("pause_circle")
	AddCircleIcon            = materialIcon("add_circle")
	CancelIcon               = materialIcon("cancel")
	LiveTvIcon               = materialIcon("live_tv")
	RateReviewIcon           = materialIcon("rate_review")
	EmojiSymbolsIcon         = materialIcon("emoji_symbols")
	StickerIcon              = materialIcon("sticky_note_2")
	HeartBrokenIcon          = materialIcon("heart_broken")
	LightbulbIcon            = materialIcon("lightbulb")
	QuestionMarkIcon         = materialIcon("question_mark")

	// Chat and composer glyphs.
	AddIcon        = materialIcon("add")
	InboxIcon      = materialIcon("inbox")
	SendIcon       = materialIcon("send")
	ReplyArrowIcon = materialIcon("reply")
	DoneAllIcon    = materialIcon("done_all")

	// Dashboard, check-in, fortune, and weather glyphs.
	NotificationsIcon     = materialIcon("notifications")
	TempleIcon            = materialIcon("temple_buddhist")
	EventIcon             = materialIcon("event")
	CalendarMonthIcon     = materialIcon("calendar_month")
	CalendarTodayIcon     = materialIcon("calendar_today")
	FireIcon              = materialIcon("local_fire_department")
	PartlyCloudyDayIcon   = materialIcon("partly_cloudy_day")
	PartlyCloudyNightIcon = materialIcon("partly_cloudy_night")
	ClearNightIcon        = materialIcon("clear_night")
	CloudOffIcon          = materialIcon("cloud_off")
	CloudIcon             = materialIcon("cloud")
	RainyIcon             = materialIcon("rainy")
	SnowyIcon             = materialIcon("weather_snowy")
	ThunderstormIcon      = materialIcon("thunderstorm")
	FoggyIcon             = materialIcon("foggy")
	GrainIcon             = materialIcon("grain")
	ThermostatIcon        = materialIcon("thermostat")
	PaletteIcon           = materialIcon("palette")
	ScheduleIcon          = materialIcon("schedule")
	ThumbUpIcon           = materialIcon("thumb_up")
	ThumbDownIcon         = materialIcon("thumb_down")
	BlockIcon             = materialIcon("block")
	ArrowLeftIcon         = materialIcon("arrow_left")
	ArrowRightIcon        = materialIcon("arrow_right")
	ArrowForwardIcon      = materialIcon("arrow_forward")
	ArrowDownIcon         = materialIcon("arrow_downward")
	RestoreIcon           = materialIcon("restore")
	LocationIcon          = materialIcon("location_on")
	DeleteIcon            = materialIcon("delete")
	SearchOffIcon         = materialIcon("search_off")
	HomeIcon              = materialIcon("home")
	CallIcon              = materialIcon("call")
	CallEndIcon           = materialIcon("call_end")
	MicIcon               = materialIcon("mic")
	MicOffIcon            = materialIcon("mic_off")
	VideocamIcon          = materialIcon("videocam")
	VideocamOffIcon       = materialIcon("videocam_off")
	ForumIcon             = materialIcon("forum")
	SwapVertIcon          = materialIcon("swap_vert")
	ClearAllIcon          = materialIcon("clear_all")
	TodayIcon             = materialIcon("today")
	WallpaperIcon         = materialIcon("wallpaper")
	StopIcon              = materialIcon("stop")
	ShareIcon             = materialIcon("share")
	TitleIcon             = materialIcon("title")
	UploadIcon            = materialIcon("upload")
	DownloadIcon          = materialIcon("download")
	DeleteSweepIcon       = materialIcon("delete_sweep")
	AttachFileIcon        = materialIcon("attach_file")
	ImageIcon             = materialIcon("image")
	SoundIcon             = materialIcon("music_note")
	CloudDoneIcon         = materialIcon("cloud_done")
	TimerOffIcon          = materialIcon("timer_off")
	ExpandLessIcon        = materialIcon("expand_less")
	ExpandMoreIcon        = materialIcon("expand_more")

	// Account activity, affiliations, security, and payment glyphs.
	CardGiftcardIcon       = materialIcon("card_giftcard")
	AutoFixHighIcon        = materialIcon("auto_fix_high")
	SortIcon               = materialIcon("sort")
	PushPinIcon            = materialIcon("push_pin")
	QuizIcon               = materialIcon("quiz")
	HistoryIcon            = materialIcon("history")
	GavelIcon              = materialIcon("gavel")
	DeleteForeverIcon      = materialIcon("delete_forever")
	SyncAltIcon            = materialIcon("sync_alt")
	CloudSyncIcon          = materialIcon("cloud_sync")
	ContactMailIcon        = materialIcon("contact_mail")
	SecurityIcon           = materialIcon("security")
	DnsIcon                = materialIcon("dns")
	DashboardCustomizeIcon = materialIcon("dashboard_customize")
	DnsFillIcon            = materialIcon("dns_fill")
	TerminalIcon           = materialIcon("terminal")
	DragIndicatorIcon      = materialIcon("drag_indicator")
	SyncIcon               = materialIcon("sync")
	InsightsIcon           = materialIcon("insights")
	HourglassTopIcon       = materialIcon("hourglass_top")
	QueryStatsIcon         = materialIcon("query_stats")
	NotificationsOffIcon   = materialIcon("notifications_off")
)
