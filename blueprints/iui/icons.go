package iui

import (
	"src.solsynth.dev/islandui/iuf/icons"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// The blueprint's icons are Google Material Symbols, drawn from the fonts
// of package icons instead of per-icon SVGs: the Outlined, Rounded and
// Sharp shapes, each in FILL 0 and FILL 1, at the library's 24px optical
// size and 400 weight. Rounded FILL 0 is the default; Icon.Shape picks the
// shape and the filled glyphs use FILL 1. Package icons generates each
// icon's codepoint from the fonts' own tables. The glyphs draw in the text
// color, as text does, so a component's TextColor styles them too.
// Production builds of iuf build shake the fonts down to the icons the app
// uses.
//
// Source: https://fonts.google.com/icons (Apache License 2.0, see
// icons/material/LICENSE). To add an icon, declare it below with its
// icons.Material… codepoint; run go generate ./icons when the fonts bring
// new ones.

func init() {
	if err := icons.Register(ui.RegisterFont); err != nil {
		panic("iui: icon fonts: " + err.Error())
	}
}

// Icon is one glyph of the blueprint's Material Symbols fonts, in any shape
// and fill, or an SVG icon wrapped by SVGIcon. The zero Icon shows no icon.
type Icon struct {
	svg    *ui.SVG
	glyph  rune
	filled bool
	shape  icons.Shape
}

// SVGIcon wraps an SVG as an Icon, for a component taking an icon the
// blueprint's font does not hold. Parse the SVG once, outside the view.
func SVGIcon(svg *ui.SVG) Icon { return Icon{svg: svg} }

// empty reports whether ic shows no icon.
func (ic Icon) empty() bool { return ic.svg == nil && ic.glyph == 0 }

// Empty reports whether ic draws no glyph.
func (ic Icon) Empty() bool { return ic.empty() }

func (ic Icon) family() string { return ic.shape.Family(ic.filled) }

// Shape returns ic drawn in Material Symbols' shape: icons.Outlined,
// icons.Rounded or icons.Sharp. Icons are Rounded by default; filled icons
// stay filled.
func (ic Icon) Shape(shape icons.Shape) Icon {
	ic.shape = shape
	return ic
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
	return el.AccessHidden(true).Unselectable()
}

// iconFunc returns the element drawing the Icon get returns, following it
// as it changes, for glyphs that swap while the window runs.
func iconFunc(get func() Icon, size float32) ui.Element {
	el := ui.Text(func() string { return string(get().glyph) }).Style(s.Of(
		s.FontSize(size), s.FixedLineHeight(size), s.Width(size), s.Height(size),
		s.NoWrap(true),
		s.Dynamic(func() s.Attr { return s.Font(get().family()) }),
	))
	return el.AccessHidden(true).Unselectable()
}

// GlyphIcon returns the unfilled Material Symbol of glyph, one of the
// icons.Material… codepoints, in the default Rounded shape, for components
// taking an Icon. Call Icon.Shape for another shape.
func GlyphIcon(glyph rune) Icon { return Icon{glyph: glyph, shape: icons.Rounded} }

// FilledGlyphIcon returns the same glyph in the default Rounded shape from
// the FILL 1 fonts.
func FilledGlyphIcon(glyph rune) Icon {
	return Icon{glyph: glyph, filled: true, shape: icons.Rounded}
}

// materialIcon returns an unfilled Material Symbol.
func materialIcon(glyph rune) Icon { return GlyphIcon(glyph) }

// materialFilledIcon returns a Material Symbol from the FILL 1 fonts.
func materialFilledIcon(glyph rune) Icon { return FilledGlyphIcon(glyph) }

var (
	SearchIcon  = materialIcon(icons.MaterialSearch)
	CloseIcon   = materialIcon(icons.MaterialClose)
	CopyIcon    = materialIcon(icons.MaterialContentCopy)
	CheckIcon   = materialIcon(icons.MaterialCheck)
	SunIcon     = materialIcon(icons.MaterialLightMode)
	MoonIcon    = materialIcon(icons.MaterialDarkMode)
	UserIcon    = materialIcon(icons.MaterialPerson)
	PlugIcon    = materialIcon(icons.MaterialExtension)
	WarningIcon = materialIcon(icons.MaterialWarning)
	ChevronIcon = materialIcon(icons.MaterialExpandMore)

	// Feed and action glyphs.
	ReplyIcon    = materialIcon(icons.MaterialChatBubble)
	BoostIcon    = materialIcon(icons.MaterialRepeat)
	UpvoteIcon   = materialIcon(icons.MaterialArrowUpward)
	ViewIcon     = materialIcon(icons.MaterialVisibility)
	RefreshIcon  = materialIcon(icons.MaterialRefresh)
	ExternalIcon = materialIcon(icons.MaterialOpenInNew)

	// Navigation and feed glyphs of the Solian desktop frame.
	GridIcon         = materialIcon(icons.MaterialGridView)
	CompassIcon      = materialIcon(icons.MaterialExplore)
	ChatListIcon     = materialIcon(icons.MaterialChat)
	UsersIcon        = materialIcon(icons.MaterialGroup)
	WalletIcon       = materialIcon(icons.MaterialAccountBalanceWallet)
	ToolsIcon        = materialIcon(icons.MaterialBuild)
	MenuIcon         = materialIcon(icons.MaterialMenu)
	MoreVerticalIcon = materialIcon(icons.MaterialMoreVert)
	MoreHorizIcon    = materialIcon(icons.MaterialMoreHoriz)
	SlidersIcon      = materialIcon(icons.MaterialTune)
	TagIcon          = materialIcon(icons.MaterialSell)
	CategoryIcon     = materialIcon(icons.MaterialCategory)
	HighlightIcon    = materialIcon(icons.MaterialHighlight)
	ConstructionIcon = materialIcon(icons.MaterialConstruction)
	ArrowBackIcon    = materialIcon(icons.MaterialArrowBack)
	ShuffleIcon      = materialIcon(icons.MaterialShuffle)
	EditIcon         = materialIcon(icons.MaterialEdit)
	SmilePlusIcon    = materialIcon(icons.MaterialAddReaction)
	PartyIcon        = materialIcon(icons.MaterialCelebration)
	ChevronLeftIcon  = materialIcon(icons.MaterialChevronLeft)
	ChevronRightIcon = materialIcon(icons.MaterialChevronRight)
	FilterIcon       = materialIcon(icons.MaterialFilterAlt)

	// Media viewer glyphs.
	ZoomInIcon      = materialIcon(icons.MaterialZoomIn)
	ZoomOutIcon     = materialIcon(icons.MaterialZoomOut)
	RotateLeftIcon  = materialIcon(icons.MaterialRotateLeft)
	RotateRightIcon = materialIcon(icons.MaterialRotateRight)
	ResetIcon       = materialIcon(icons.MaterialRestartAlt)
	// OriginalQualityIcon and CompressedQualityIcon are the lightbox's
	// quality toggle: HD to load the original file, SD to go back to the
	// compressed preview.
	OriginalQualityIcon   = materialIcon(icons.MaterialHd)
	CompressedQualityIcon = materialIcon(icons.MaterialSd)

	// Auth and security glyphs.
	LoginIcon         = materialIcon(icons.MaterialLogin)
	LogoutIcon        = materialIcon(icons.MaterialLogout)
	PersonAddIcon     = materialIcon(icons.MaterialPersonAdd)
	LockIcon          = materialIcon(icons.MaterialLock)
	PasswordIcon      = materialIcon(icons.MaterialPassword)
	MailIcon          = materialIcon(icons.MaterialMail)
	TimerIcon         = materialIcon(icons.MaterialTimer)
	KeyIcon           = materialIcon(icons.MaterialKey)
	KeyOffIcon        = materialIcon(icons.MaterialKeyOff)
	QRCodeIcon        = materialIcon(icons.MaterialQrCode2)
	FingerprintIcon   = materialIcon(icons.MaterialFingerprint)
	GlobeIcon         = materialIcon(icons.MaterialTravelExplore)
	SwapHorizIcon     = materialIcon(icons.MaterialSwapHoriz)
	ErrorIcon         = materialIcon(icons.MaterialError)
	VisibilityOffIcon = materialIcon(icons.MaterialVisibilityOff)
	DescriptionIcon   = materialIcon(icons.MaterialDescription)

	// Account hub glyphs.
	SettingsIcon         = materialIcon(icons.MaterialSettings)
	ManageAccountsIcon   = materialIcon(icons.MaterialManageAccounts)
	InfoIcon             = materialIcon(icons.MaterialInfo)
	WorkspacePremiumIcon = materialIcon(icons.MaterialWorkspacePremium)
	TrendingUpIcon       = materialIcon(icons.MaterialTrendingUp)
	StorefrontIcon       = materialIcon(icons.MaterialStorefront)
	KeyboardArrowUpIcon  = materialIcon(icons.MaterialKeyboardArrowUp)
	MoodIcon             = materialIcon(icons.MaterialMood)
	VerifiedIcon         = materialIcon(icons.MaterialVerified)
	KidStarIcon          = materialIcon(icons.MaterialKidStar)
	SmartToyIcon         = materialIcon(icons.MaterialSmartToy)
	AccountBalanceIcon   = materialIcon(icons.MaterialAccountBalance)

	// Filled badge and mark glyphs (Material Symbols fill=1).
	VerifiedFillIcon         = materialFilledIcon(icons.MaterialVerified)
	KidStarFillIcon          = materialFilledIcon(icons.MaterialKidStar)
	SmartToyFillIcon         = materialFilledIcon(icons.MaterialSmartToy)
	AccountBalanceFillIcon   = materialFilledIcon(icons.MaterialAccountBalance)
	BuildCircleFillIcon      = materialFilledIcon(icons.MaterialBuildCircle)
	PaletteFillIcon          = materialFilledIcon(icons.MaterialPalette)
	MasksFillIcon            = materialFilledIcon(icons.MaterialMasks)
	FavoriteFillIcon         = materialFilledIcon(icons.MaterialFavorite)
	StarFillIcon             = materialFilledIcon(icons.MaterialStar)
	WorkspacePremiumFillIcon = materialFilledIcon(icons.MaterialWorkspacePremium)

	// Timeline activity and discovery glyphs.
	PublicIcon               = materialIcon(icons.MaterialPublic)
	AccountCircleIcon        = materialIcon(icons.MaterialAccountCircle)
	AutoStoriesIcon          = materialIcon(icons.MaterialAutoStories)
	SportsEsportsIcon        = materialIcon(icons.MaterialSportsEsports)
	MusicNoteIcon            = materialIcon(icons.MaterialMusicNote)
	FitnessCenterIcon        = materialIcon(icons.MaterialFitnessCenter)
	CodeIcon                 = materialIcon(icons.MaterialCode)
	BugReportIcon            = materialIcon(icons.MaterialBugReport)
	BrushIcon                = materialIcon(icons.MaterialBrush)
	ChecklistIcon            = materialIcon(icons.MaterialChecklist)
	FolderIcon               = materialIcon(icons.MaterialFolder)
	RocketLaunchIcon         = materialIcon(icons.MaterialRocketLaunch)
	MenuBookIcon             = materialIcon(icons.MaterialMenuBook)
	MovieIcon                = materialIcon(icons.MaterialMovie)
	TaskAltIcon              = materialIcon(icons.MaterialTaskAlt)
	PodcastsIcon             = materialIcon(icons.MaterialPodcasts)
	StarIcon                 = materialIcon(icons.MaterialStar)
	FavoriteIcon             = materialIcon(icons.MaterialFavorite)
	BookmarkAddedIcon        = materialIcon(icons.MaterialBookmarkAdded)
	BookmarkIcon             = materialIcon(icons.MaterialBookmark)
	GroupAddIcon             = materialIcon(icons.MaterialGroupAdd)
	BadgeIcon                = materialIcon(icons.MaterialBadge)
	BoltIcon                 = materialIcon(icons.MaterialBolt)
	PlayCircleIcon           = materialIcon(icons.MaterialPlayCircle)
	PauseIcon                = materialIcon(icons.MaterialPause)
	CheckCircleIcon          = materialIcon(icons.MaterialCheckCircle)
	RadioButtonCheckedIcon   = materialIcon(icons.MaterialRadioButtonChecked)
	RadioButtonUncheckedIcon = materialIcon(icons.MaterialRadioButtonUnchecked)
	PauseCircleIcon          = materialIcon(icons.MaterialPauseCircle)
	AddCircleIcon            = materialIcon(icons.MaterialAddCircle)
	CancelIcon               = materialIcon(icons.MaterialCancel)
	LiveTvIcon               = materialIcon(icons.MaterialLiveTv)
	RateReviewIcon           = materialIcon(icons.MaterialRateReview)
	EmojiSymbolsIcon         = materialIcon(icons.MaterialEmojiSymbols)
	StickerIcon              = materialIcon(icons.MaterialStickyNote2)
	HeartBrokenIcon          = materialIcon(icons.MaterialHeartBroken)
	LightbulbIcon            = materialIcon(icons.MaterialLightbulb)
	QuestionMarkIcon         = materialIcon(icons.MaterialQuestionMark)

	// Music library and playback glyphs.
	LibraryMusicIcon        = materialIcon(icons.MaterialLibraryMusic)
	LibraryMusicFillIcon    = materialFilledIcon(icons.MaterialLibraryMusic)
	PlayArrowFillIcon       = materialFilledIcon(icons.MaterialPlayArrow)
	PauseFillIcon           = materialFilledIcon(icons.MaterialPause)
	SkipNextFillIcon        = materialFilledIcon(icons.MaterialSkipNext)
	SkipPreviousFillIcon    = materialFilledIcon(icons.MaterialSkipPrevious)
	RepeatFillIcon          = materialFilledIcon(icons.MaterialRepeat)
	RepeatOneFillIcon       = materialFilledIcon(icons.MaterialRepeatOne)
	QueueMusicFillIcon      = materialFilledIcon(icons.MaterialQueueMusic)
	LyricsFillIcon          = materialFilledIcon(icons.MaterialLyrics)
	VolumeUpFillIcon        = materialFilledIcon(icons.MaterialVolumeUp)
	VolumeOffFillIcon       = materialFilledIcon(icons.MaterialVolumeOff)
	PlaylistAddFillIcon     = materialFilledIcon(icons.MaterialPlaylistAdd)
	CompassFillIcon         = materialFilledIcon(icons.MaterialExplore)
	SearchFillIcon          = materialFilledIcon(icons.MaterialSearch)
	UsersFillIcon           = materialFilledIcon(icons.MaterialGroup)
	SettingsFillIcon        = materialFilledIcon(icons.MaterialSettings)
	DownloadFillIcon        = materialFilledIcon(icons.MaterialDownload)
	ShuffleFillIcon         = materialFilledIcon(icons.MaterialShuffle)
	TuneFillIcon            = materialFilledIcon(icons.MaterialTune)
	AlbumFillIcon           = materialFilledIcon(icons.MaterialAlbum)
	DevicesFillIcon         = materialFilledIcon(icons.MaterialDevices)
	WifiFillIcon            = materialFilledIcon(icons.MaterialWifi)
	EqualizerFillIcon       = materialFilledIcon(icons.MaterialEqualizer)
	AlbumIcon               = materialIcon(icons.MaterialAlbum)
	PlayArrowIcon           = materialIcon(icons.MaterialPlayArrow)
	SkipNextIcon            = materialIcon(icons.MaterialSkipNext)
	SkipPreviousIcon        = materialIcon(icons.MaterialSkipPrevious)
	RepeatIcon              = materialIcon(icons.MaterialRepeat)
	RepeatOneIcon           = materialIcon(icons.MaterialRepeatOne)
	QueueMusicIcon          = materialIcon(icons.MaterialQueueMusic)
	LyricsIcon              = materialIcon(icons.MaterialLyrics)
	VolumeUpIcon            = materialIcon(icons.MaterialVolumeUp)
	VolumeOffIcon           = materialIcon(icons.MaterialVolumeOff)
	DownloadDoneIcon        = materialIcon(icons.MaterialDownloadDone)
	DevicesIcon             = materialIcon(icons.MaterialDevices)
	PlaylistAddIcon         = materialIcon(icons.MaterialPlaylistAdd)
	WifiIcon                = materialIcon(icons.MaterialWifi)
	WifiOffIcon             = materialIcon(icons.MaterialWifiOff)
	EqualizerIcon           = materialIcon(icons.MaterialEqualizer)
	BackupIcon              = materialIcon(icons.MaterialBackup)
	PictureInPictureAltIcon = materialIcon(icons.MaterialPictureInPictureAlt)

	// Chat and composer glyphs.
	AddIcon        = materialIcon(icons.MaterialAdd)
	InboxIcon      = materialIcon(icons.MaterialInbox)
	SendIcon       = materialIcon(icons.MaterialSend)
	ReplyArrowIcon = materialIcon(icons.MaterialReply)
	DoneAllIcon    = materialIcon(icons.MaterialDoneAll)

	// Dashboard, check-in, fortune, and weather glyphs.
	NotificationsIcon     = materialIcon(icons.MaterialNotifications)
	TempleIcon            = materialIcon(icons.MaterialTempleBuddhist)
	EventIcon             = materialIcon(icons.MaterialEvent)
	CalendarMonthIcon     = materialIcon(icons.MaterialCalendarMonth)
	CalendarTodayIcon     = materialIcon(icons.MaterialCalendarToday)
	FireIcon              = materialIcon(icons.MaterialLocalFireDepartment)
	PartlyCloudyDayIcon   = materialIcon(icons.MaterialPartlyCloudyDay)
	PartlyCloudyNightIcon = materialIcon(icons.MaterialPartlyCloudyNight)
	ClearNightIcon        = materialIcon(icons.MaterialClearNight)
	CloudOffIcon          = materialIcon(icons.MaterialCloudOff)
	CloudIcon             = materialIcon(icons.MaterialCloud)
	RainyIcon             = materialIcon(icons.MaterialRainy)
	SnowyIcon             = materialIcon(icons.MaterialWeatherSnowy)
	ThunderstormIcon      = materialIcon(icons.MaterialThunderstorm)
	FoggyIcon             = materialIcon(icons.MaterialFoggy)
	GrainIcon             = materialIcon(icons.MaterialGrain)
	ThermostatIcon        = materialIcon(icons.MaterialThermostat)
	PaletteIcon           = materialIcon(icons.MaterialPalette)
	ScheduleIcon          = materialIcon(icons.MaterialSchedule)
	ThumbUpIcon           = materialIcon(icons.MaterialThumbUp)
	ThumbDownIcon         = materialIcon(icons.MaterialThumbDown)
	BlockIcon             = materialIcon(icons.MaterialBlock)
	ArrowLeftIcon         = materialIcon(icons.MaterialArrowLeft)
	ArrowRightIcon        = materialIcon(icons.MaterialArrowRight)
	ArrowForwardIcon      = materialIcon(icons.MaterialArrowForward)
	ArrowDownIcon         = materialIcon(icons.MaterialArrowDownward)
	RestoreIcon           = materialIcon(icons.MaterialRestore)
	LocationIcon          = materialIcon(icons.MaterialLocationOn)
	DeleteIcon            = materialIcon(icons.MaterialDelete)
	SearchOffIcon         = materialIcon(icons.MaterialSearchOff)
	HomeIcon              = materialIcon(icons.MaterialHome)
	CallIcon              = materialIcon(icons.MaterialCall)
	CallEndIcon           = materialIcon(icons.MaterialCallEnd)
	MicIcon               = materialIcon(icons.MaterialMic)
	MicOffIcon            = materialIcon(icons.MaterialMicOff)
	VideocamIcon          = materialIcon(icons.MaterialVideocam)
	VideocamOffIcon       = materialIcon(icons.MaterialVideocamOff)
	ScreenShareIcon       = materialIcon(icons.MaterialScreenShare)
	ViewListIcon          = materialIcon(icons.MaterialViewList)
	ForumIcon             = materialIcon(icons.MaterialForum)
	SwapVertIcon          = materialIcon(icons.MaterialSwapVert)
	ClearAllIcon          = materialIcon(icons.MaterialClearAll)
	TodayIcon             = materialIcon(icons.MaterialToday)
	WallpaperIcon         = materialIcon(icons.MaterialWallpaper)
	StopIcon              = materialIcon(icons.MaterialStop)
	ShareIcon             = materialIcon(icons.MaterialShare)
	TitleIcon             = materialIcon(icons.MaterialTitle)
	UploadIcon            = materialIcon(icons.MaterialUpload)
	DownloadIcon          = materialIcon(icons.MaterialDownload)
	DeleteSweepIcon       = materialIcon(icons.MaterialDeleteSweep)
	AttachFileIcon        = materialIcon(icons.MaterialAttachFile)
	ImageIcon             = materialIcon(icons.MaterialImage)
	SoundIcon             = materialIcon(icons.MaterialMusicNote)
	CloudDoneIcon         = materialIcon(icons.MaterialCloudDone)
	TimerOffIcon          = materialIcon(icons.MaterialTimerOff)
	ExpandLessIcon        = materialIcon(icons.MaterialExpandLess)
	ExpandMoreIcon        = materialIcon(icons.MaterialExpandMore)

	// Account activity, affiliations, security, and payment glyphs.
	CardGiftcardIcon       = materialIcon(icons.MaterialCardGiftcard)
	AutoFixHighIcon        = materialIcon(icons.MaterialAutoFixHigh)
	SortIcon               = materialIcon(icons.MaterialSort)
	PushPinIcon            = materialIcon(icons.MaterialPushPin)
	QuizIcon               = materialIcon(icons.MaterialQuiz)
	HistoryIcon            = materialIcon(icons.MaterialHistory)
	GavelIcon              = materialIcon(icons.MaterialGavel)
	DeleteForeverIcon      = materialIcon(icons.MaterialDeleteForever)
	SyncAltIcon            = materialIcon(icons.MaterialSyncAlt)
	CloudSyncIcon          = materialIcon(icons.MaterialCloudSync)
	ContactMailIcon        = materialIcon(icons.MaterialContactMail)
	SecurityIcon           = materialIcon(icons.MaterialSecurity)
	DnsIcon                = materialIcon(icons.MaterialDns)
	DashboardCustomizeIcon = materialIcon(icons.MaterialDashboardCustomize)
	DnsFillIcon            = materialFilledIcon(icons.MaterialDns)
	TerminalIcon           = materialIcon(icons.MaterialTerminal)
	DragIndicatorIcon      = materialIcon(icons.MaterialDragIndicator)
	SyncIcon               = materialIcon(icons.MaterialSync)
	InsightsIcon           = materialIcon(icons.MaterialInsights)
	HourglassTopIcon       = materialIcon(icons.MaterialHourglassTop)
	QueryStatsIcon         = materialIcon(icons.MaterialQueryStats)
	NotificationsOffIcon   = materialIcon(icons.MaterialNotificationsOff)
)
