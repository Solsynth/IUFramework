// Code generated from internal/core; DO NOT EDIT.

package iuf

import (
	context "context"
	fs "io/fs"
	"src.solsynth.dev/islandui/iuf/internal/core"
	transfer "src.solsynth.dev/islandui/iuf/transfer"
)

// Types.
type AboutPanelOptions = core.AboutPanelOptions
type ActivationPolicy = core.ActivationPolicy
type Application = core.Application
type Archive = core.Archive
type AuthRequest = core.AuthRequest
type AuthResponse = core.AuthResponse
type Autoplay = core.Autoplay
type Autosave = core.Autosave
type BackgroundThrottling = core.BackgroundThrottling
type BadgeAlignment = core.BadgeAlignment
type BadgeShape = core.BadgeShape
type BarItem = core.BarItem
type BarStyle = core.BarStyle
type CallInfo = core.CallInfo
type CaptureKind = core.CaptureKind
type CaptureState = core.CaptureState
type CertificateError = core.CertificateError
type Channel[T any] = core.Channel[T]
type ClientCertificate = core.ClientCertificate
type ClientCertificateRequest = core.ClientCertificateRequest
type ClientCertificateResponse = core.ClientCertificateResponse
type ClipboardModule = core.ClipboardModule
type ClipboardOptions = core.ClipboardOptions
type CloseEvent = core.CloseEvent
type ConsoleLevel = core.ConsoleLevel
type ConsoleMessage = core.ConsoleMessage
type Content = core.Content
type ContentRules = core.ContentRules
type ContextMenuEvent = core.ContextMenuEvent
type Cookie = core.Cookie
type CookieFilter = core.CookieFilter
type CookieSameSite = core.CookieSameSite
type CookiesModule = core.CookiesModule
type DMABUFRenderer = core.DMABUFRenderer
type DevTools = core.DevTools
type DialogModule = core.DialogModule
type Dock = core.Dock
type Document[T any] = core.Document[T]
type DocumentService[T any] = core.DocumentService[T]
type DocumentState = core.DocumentState
type DocumentType = core.DocumentType
type Documents[T any] = core.Documents[T]
type DocumentsOptions[T any] = core.DocumentsOptions[T]
type Download = core.Download
type DownloadControl = core.DownloadControl
type DownloadEvent = core.DownloadEvent
type DragOptions = core.DragOptions
type DragResult = core.DragResult
type EvalError = core.EvalError
type Event[T any] = core.Event[T]
type FileChooser = core.FileChooser
type FileDragOptions = core.FileDragOptions
type FileDropEvent = core.FileDropEvent
type FileFilter = core.FileFilter
type FindOptions = core.FindOptions
type FindResult = core.FindResult
type FlyoutOptions = core.FlyoutOptions
type HapticsModule = core.HapticsModule
type IncomingShare = core.IncomingShare
type InstalledApp = core.InstalledApp
type JumpList = core.JumpList
type JumpListTask = core.JumpListTask
type LaunchOptions = core.LaunchOptions
type LoadError = core.LoadError
type Margins = core.Margins
type MemoryTarget = core.MemoryTarget
type Menu = core.Menu
type MenuIcon = core.MenuIcon
type MenuItem = core.MenuItem
type MenuItemType = core.MenuItemType
type MenuRole = core.MenuRole
type MessageOptions = core.MessageOptions
type MessageResult = core.MessageResult
type MessageType = core.MessageType
type Middleware = core.Middleware
type NativeError = core.NativeError
type NativePlugin = core.NativePlugin
type NavigateEvent = core.NavigateEvent
type Notification = core.Notification
type NotificationAction = core.NotificationAction
type NotificationLevel = core.NotificationLevel
type NotificationOptions = core.NotificationOptions
type NotificationSender = core.NotificationSender
type OpenDialogOptions = core.OpenDialogOptions
type Orientation = core.Orientation
type PDFOptions = core.PDFOptions
type Page = core.Page
type PageOptions = core.PageOptions
type PageSize = core.PageSize
type PathName = core.PathName
type Permission = core.Permission
type PermissionRequest = core.PermissionRequest
type Placement = core.Placement
type Plugin = core.Plugin
type PluginView = core.PluginView
type Point = core.Point
type Preventable = core.Preventable
type ProgressBar = core.ProgressBar
type ProgressState = core.ProgressState
type QuitEvent = core.QuitEvent
type Rectangle = core.Rectangle
type Region = core.Region
type SVGImage = core.SVGImage
type SaveDialogOptions = core.SaveDialogOptions
type Session = core.Session
type SessionOptions = core.SessionOptions
type SessionProxyConfig = core.SessionProxyConfig
type ShareOptions = core.ShareOptions
type Sheet = core.Sheet
type SheetOptions = core.SheetOptions
type ShellModule = core.ShellModule
type SiteData = core.SiteData
type Size = core.Size
type Source[T any] = core.Source[T]
type SystemBarsModule = core.SystemBarsModule
type TabItem = core.TabItem
type Tabs = core.Tabs
type ThemeModule = core.ThemeModule
type ThemePreferences = core.ThemePreferences
type ThemeSource = core.ThemeSource
type ThumbButton = core.ThumbButton
type TitleBarStyle = core.TitleBarStyle
type TitleEvent = core.TitleEvent
type Tray = core.Tray
type TrayOptions = core.TrayOptions
type Update = core.Update
type UpdateSource = core.UpdateSource
type UpdaterModule = core.UpdaterModule
type Vibrancy = core.Vibrancy
type WebView = core.WebView
type WebViewOptions = core.WebViewOptions
type Window = core.Window
type WindowButtons = core.WindowButtons
type WindowOpenRequest = core.WindowOpenRequest
type WindowOptions = core.WindowOptions
type WindowState = core.WindowState
type WindowStateStore = core.WindowStateStore

// Constants.
const ActivationPolicyAccessory = core.ActivationPolicyAccessory
const ActivationPolicyProhibited = core.ActivationPolicyProhibited
const ActivationPolicyRegular = core.ActivationPolicyRegular
const AutoplayAllow = core.AutoplayAllow
const AutoplayUserGesture = core.AutoplayUserGesture
const AutosaveInPlace = core.AutosaveInPlace
const AutosaveOff = core.AutosaveOff
const BadgeAlignCenter = core.BadgeAlignCenter
const BadgeAlignLeft = core.BadgeAlignLeft
const BadgeAlignRight = core.BadgeAlignRight
const BadgeShapePill = core.BadgeShapePill
const BadgeShapeRounded = core.BadgeShapeRounded
const BadgeShapeSquare = core.BadgeShapeSquare
const BarStyleAuto = core.BarStyleAuto
const BarStyleDark = core.BarStyleDark
const BarStyleLight = core.BarStyleLight
const CaptureActive = core.CaptureActive
const CaptureCamera = core.CaptureCamera
const CaptureDisplay = core.CaptureDisplay
const CaptureMicrophone = core.CaptureMicrophone
const CaptureMuted = core.CaptureMuted
const CaptureNone = core.CaptureNone
const ConsoleDebug = core.ConsoleDebug
const ConsoleError = core.ConsoleError
const ConsoleInfo = core.ConsoleInfo
const ConsoleLog = core.ConsoleLog
const ConsoleWarn = core.ConsoleWarn
const ContextMenuBack = core.ContextMenuBack
const ContextMenuCopy = core.ContextMenuCopy
const ContextMenuCopyImage = core.ContextMenuCopyImage
const ContextMenuCopyImageURL = core.ContextMenuCopyImageURL
const ContextMenuCopyLink = core.ContextMenuCopyLink
const ContextMenuCopyMediaURL = core.ContextMenuCopyMediaURL
const ContextMenuCut = core.ContextMenuCut
const ContextMenuDelete = core.ContextMenuDelete
const ContextMenuDownloadImage = core.ContextMenuDownloadImage
const ContextMenuDownloadLink = core.ContextMenuDownloadLink
const ContextMenuDownloadMedia = core.ContextMenuDownloadMedia
const ContextMenuEmoji = core.ContextMenuEmoji
const ContextMenuForward = core.ContextMenuForward
const ContextMenuInspect = core.ContextMenuInspect
const ContextMenuLookUp = core.ContextMenuLookUp
const ContextMenuMediaControls = core.ContextMenuMediaControls
const ContextMenuMediaFullScreen = core.ContextMenuMediaFullScreen
const ContextMenuMediaLoop = core.ContextMenuMediaLoop
const ContextMenuOpenFrameInNewWindow = core.ContextMenuOpenFrameInNewWindow
const ContextMenuOpenImageInNewWindow = core.ContextMenuOpenImageInNewWindow
const ContextMenuOpenLink = core.ContextMenuOpenLink
const ContextMenuOpenLinkInNewWindow = core.ContextMenuOpenLinkInNewWindow
const ContextMenuOpenMediaInNewWindow = core.ContextMenuOpenMediaInNewWindow
const ContextMenuPaste = core.ContextMenuPaste
const ContextMenuPasteAndMatchStyle = core.ContextMenuPasteAndMatchStyle
const ContextMenuPictureInPicture = core.ContextMenuPictureInPicture
const ContextMenuPrint = core.ContextMenuPrint
const ContextMenuRedo = core.ContextMenuRedo
const ContextMenuReload = core.ContextMenuReload
const ContextMenuSearchWeb = core.ContextMenuSearchWeb
const ContextMenuSelectAll = core.ContextMenuSelectAll
const ContextMenuShare = core.ContextMenuShare
const ContextMenuSpellingGuess = core.ContextMenuSpellingGuess
const ContextMenuStop = core.ContextMenuStop
const ContextMenuUndo = core.ContextMenuUndo
const CookieSameSiteLax = core.CookieSameSiteLax
const CookieSameSiteNone = core.CookieSameSiteNone
const CookieSameSiteStrict = core.CookieSameSiteStrict
const DMABUFRendererAuto = core.DMABUFRendererAuto
const DMABUFRendererOff = core.DMABUFRendererOff
const DMABUFRendererOn = core.DMABUFRendererOn
const DevToolsAuto = core.DevToolsAuto
const DevToolsDisabled = core.DevToolsDisabled
const DevToolsEnabled = core.DevToolsEnabled
const MemoryLow = core.MemoryLow
const MemoryNormal = core.MemoryNormal
const MenuItemCheckbox = core.MenuItemCheckbox
const MenuItemNormal = core.MenuItemNormal
const MenuItemRadio = core.MenuItemRadio
const MenuItemSeparator = core.MenuItemSeparator
const MenuItemSubmenu = core.MenuItemSubmenu
const MessageError = core.MessageError
const MessageInfo = core.MessageInfo
const MessageNone = core.MessageNone
const MessageQuestion = core.MessageQuestion
const MessageWarning = core.MessageWarning
const NotificationActive = core.NotificationActive
const NotificationPassive = core.NotificationPassive
const NotificationTimeSensitive = core.NotificationTimeSensitive
const OrientationAny = core.OrientationAny
const OrientationLandscape = core.OrientationLandscape
const OrientationLandscapeLeft = core.OrientationLandscapeLeft
const OrientationLandscapeRight = core.OrientationLandscapeRight
const OrientationPortrait = core.OrientationPortrait
const OrientationPortraitUpsideDown = core.OrientationPortraitUpsideDown
const PathAppData = core.PathAppData
const PathCache = core.PathCache
const PathDesktop = core.PathDesktop
const PathDocuments = core.PathDocuments
const PathDownloads = core.PathDownloads
const PathExe = core.PathExe
const PathHome = core.PathHome
const PathLogs = core.PathLogs
const PathMusic = core.PathMusic
const PathPictures = core.PathPictures
const PathResources = core.PathResources
const PathTemp = core.PathTemp
const PathUserData = core.PathUserData
const PathVideos = core.PathVideos
const PermissionCamera = core.PermissionCamera
const PermissionGeolocation = core.PermissionGeolocation
const PermissionMicrophone = core.PermissionMicrophone
const PermissionNotifications = core.PermissionNotifications
const PlacementBottom = core.PlacementBottom
const PlacementBottomEnd = core.PlacementBottomEnd
const PlacementBottomStart = core.PlacementBottomStart
const PlacementLeft = core.PlacementLeft
const PlacementLeftEnd = core.PlacementLeftEnd
const PlacementLeftStart = core.PlacementLeftStart
const PlacementRight = core.PlacementRight
const PlacementRightEnd = core.PlacementRightEnd
const PlacementRightStart = core.PlacementRightStart
const PlacementTop = core.PlacementTop
const PlacementTopEnd = core.PlacementTopEnd
const PlacementTopStart = core.PlacementTopStart
const ProgressError = core.ProgressError
const ProgressIndeterminate = core.ProgressIndeterminate
const ProgressNone = core.ProgressNone
const ProgressNormal = core.ProgressNormal
const ProgressPaused = core.ProgressPaused
const RoleAbout = core.RoleAbout
const RoleAlignCenter = core.RoleAlignCenter
const RoleAlignLeft = core.RoleAlignLeft
const RoleAlignRight = core.RoleAlignRight
const RoleAppMenu = core.RoleAppMenu
const RoleBold = core.RoleBold
const RoleClose = core.RoleClose
const RoleCopy = core.RoleCopy
const RoleCut = core.RoleCut
const RoleDelete = core.RoleDelete
const RoleDuplicate = core.RoleDuplicate
const RoleEditMenu = core.RoleEditMenu
const RoleFileMenu = core.RoleFileMenu
const RoleForceReload = core.RoleForceReload
const RoleFormatMenu = core.RoleFormatMenu
const RoleFront = core.RoleFront
const RoleHelp = core.RoleHelp
const RoleHide = core.RoleHide
const RoleHideOthers = core.RoleHideOthers
const RoleItalic = core.RoleItalic
const RoleMinimize = core.RoleMinimize
const RoleMoveTo = core.RoleMoveTo
const RoleNew = core.RoleNew
const RoleOpen = core.RoleOpen
const RoleOpenRecent = core.RoleOpenRecent
const RolePaste = core.RolePaste
const RolePasteAndMatchStyle = core.RolePasteAndMatchStyle
const RoleQuit = core.RoleQuit
const RoleRedo = core.RoleRedo
const RoleReload = core.RoleReload
const RoleRename = core.RoleRename
const RoleResetZoom = core.RoleResetZoom
const RoleRevert = core.RoleRevert
const RoleSave = core.RoleSave
const RoleSaveAs = core.RoleSaveAs
const RoleSelectAll = core.RoleSelectAll
const RoleServices = core.RoleServices
const RoleStartSpeaking = core.RoleStartSpeaking
const RoleStopSpeaking = core.RoleStopSpeaking
const RoleStrikethrough = core.RoleStrikethrough
const RoleToggleDevTools = core.RoleToggleDevTools
const RoleToggleFullScreen = core.RoleToggleFullScreen
const RoleUnderline = core.RoleUnderline
const RoleUndo = core.RoleUndo
const RoleUnhide = core.RoleUnhide
const RoleViewMenu = core.RoleViewMenu
const RoleWindow = core.RoleWindow
const RoleWindowMenu = core.RoleWindowMenu
const RoleZoom = core.RoleZoom
const RoleZoomIn = core.RoleZoomIn
const RoleZoomOut = core.RoleZoomOut
const SiteDataAll = core.SiteDataAll
const SiteDataCaches = core.SiteDataCaches
const SiteDataCookies = core.SiteDataCookies
const SiteDataIndexedDB = core.SiteDataIndexedDB
const SiteDataLocalStorage = core.SiteDataLocalStorage
const SiteDataServiceWorkers = core.SiteDataServiceWorkers
const ThemeDark = core.ThemeDark
const ThemeLight = core.ThemeLight
const ThemeSystem = core.ThemeSystem
const ThrottlingOff = core.ThrottlingOff
const ThrottlingOn = core.ThrottlingOn
const TitleBarDefault = core.TitleBarDefault
const TitleBarHidden = core.TitleBarHidden
const TitleBarHiddenInset = core.TitleBarHiddenInset
const Version = core.Version
const VibrancyAcrylic = core.VibrancyAcrylic
const VibrancyContent = core.VibrancyContent
const VibrancyFullScreenUI = core.VibrancyFullScreenUI
const VibrancyGlass = core.VibrancyGlass
const VibrancyGlassClear = core.VibrancyGlassClear
const VibrancyHUD = core.VibrancyHUD
const VibrancyHeader = core.VibrancyHeader
const VibrancyMenu = core.VibrancyMenu
const VibrancyMica = core.VibrancyMica
const VibrancyNone = core.VibrancyNone
const VibrancyPopover = core.VibrancyPopover
const VibrancySelection = core.VibrancySelection
const VibrancySheet = core.VibrancySheet
const VibrancySidebar = core.VibrancySidebar
const VibrancyTabbed = core.VibrancyTabbed
const VibrancyTitlebar = core.VibrancyTitlebar
const VibrancyTooltip = core.VibrancyTooltip
const VibrancyUnderPage = core.VibrancyUnderPage
const VibrancyUnderWindow = core.VibrancyUnderWindow
const VibrancyWindow = core.VibrancyWindow

// Variables.
var App = core.App
var Clipboard = core.Clipboard
var Cookies = core.Cookies
var Dialog = core.Dialog
var ErrCanceled = core.ErrCanceled
var ErrChannelClosed = core.ErrChannelClosed
var ErrClipboardChanged = core.ErrClipboardChanged
var ErrClipboardPersistence = core.ErrClipboardPersistence
var ErrClipboardReentrant = core.ErrClipboardReentrant
var ErrDocumentChanged = core.ErrDocumentChanged
var ErrDownloadCanceled = core.ErrDownloadCanceled
var ErrNoWindow = core.ErrNoWindow
var ErrNotificationsDenied = core.ErrNotificationsDenied
var ErrSourceClosed = core.ErrSourceClosed
var ErrUpdatesDisabled = core.ErrUpdatesDisabled
var Haptics = core.Haptics
var PageA3 = core.PageA3
var PageA4 = core.PageA4
var PageA5 = core.PageA5
var PageLegal = core.PageLegal
var PageLetter = core.PageLetter
var PageTabloid = core.PageTabloid
var Shell = core.Shell
var SystemBars = core.SystemBars
var Theme = core.Theme
var Updater = core.Updater

// Functions.
func AndroidContext() uintptr {
	return core.AndroidContext()
}
func Bind(services ...any) {
	core.Bind(services...)
}
func BindAs(name string, service any) {
	core.BindAs(name, service)
}
func BindWindowControls() {
	core.BindWindowControls()
}
func CallerPage(ctx context.Context) *Page {
	return core.CallerPage(ctx)
}
func CallerWindow(ctx context.Context) *Window {
	return core.CallerWindow(ctx)
}
func ClearNotifications() {
	core.ClearNotifications()
}
func CompareUpdateVersions(a string, b string) int {
	return core.CompareUpdateVersions(a, b)
}
func CompileContentRules(id string, rules string) (*ContentRules, error) {
	return core.CompileContentRules(id, rules)
}
func ControlDownload(e *DownloadEvent) *DownloadControl {
	return core.ControlDownload(e)
}
func CurrentWindow() *Window {
	return core.CurrentWindow()
}
func DefaultSession() *Session {
	return core.DefaultSession()
}
func EvalAs[T any](p *Page, code string) (T, error) {
	return core.EvalAs[T](p, code)
}
func FocusedWindow() *Window {
	return core.FocusedWindow()
}
func GenerateTypeScript() ([]byte, error) {
	return core.GenerateTypeScript()
}
func Intercept(ms ...Middleware) {
	core.Intercept(ms...)
}
func IsDev() bool {
	return core.IsDev()
}
func JavaVM() uintptr {
	return core.JavaVM()
}
func KeepState(v any) {
	core.KeepState(v)
}
func Native(id string) *NativePlugin {
	return core.Native(id)
}
func NewDocuments[T any](opts DocumentsOptions[T]) *Documents[T] {
	return core.NewDocuments[T](opts)
}
func NewEphemeralSession() *Session {
	return core.NewEphemeralSession()
}
func NewEvent[T any](name string) *Event[T] {
	return core.NewEvent[T](name)
}
func NewFlyout(opts FlyoutOptions) *Window {
	return core.NewFlyout(opts)
}
func NewMenu(items []*MenuItem) *Menu {
	return core.NewMenu(items)
}
func NewMenuIcon(data []byte, template bool) (*MenuIcon, error) {
	return core.NewMenuIcon(data, template)
}
func NewMenuIconSVG(s SVGImage, template bool) (*MenuIcon, error) {
	return core.NewMenuIconSVG(s, template)
}
func NewNotification(opts NotificationOptions) *Notification {
	return core.NewNotification(opts)
}
func NewPluginView(w *Window, viewType string, args any) (*PluginView, error) {
	return core.NewPluginView(w, viewType, args)
}
func NewSession(name string) *Session {
	return core.NewSession(name)
}
func NewSessionWithOptions(opts SessionOptions) (*Session, error) {
	return core.NewSessionWithOptions(opts)
}
func NewTabs(items ...TabItem) (*Tabs, error) {
	return core.NewTabs(items...)
}
func NewTray(opts TrayOptions) (*Tray, error) {
	return core.NewTray(opts)
}
func NewWindow(opts WindowOptions) *Window {
	return core.NewWindow(opts)
}
func NotificationSendersSupported() bool {
	return core.NotificationSendersSupported()
}
func NotificationsSupported() bool {
	return core.NotificationsSupported()
}
func PresentSheet(parent *Window, child *Window, opts SheetOptions) *Sheet {
	return core.PresentSheet(parent, child, opts)
}
func RunOnMain(fn func()) {
	core.RunOnMain(fn)
}
func Separator() *MenuItem {
	return core.Separator()
}
func SetBarItems(w *Window, items ...BarItem) {
	core.SetBarItems(w, items...)
}
func SetFrontend(fsys fs.FS) {
	core.SetFrontend(fsys)
}
func SetOrientations(o Orientation) {
	core.SetOrientations(o)
}
func Share(o ShareOptions) error {
	return core.Share(o)
}
func StartFileDrag(ctx context.Context, w *Window, files []transfer.FilePromise, options FileDragOptions) error {
	return core.StartFileDrag(ctx, w, files, options)
}
func StatIdentity(info fs.FileInfo) fs.FileInfo {
	return core.StatIdentity(info)
}
func Use(ps ...Plugin) {
	core.Use(ps...)
}
func WebViewAvailable() bool {
	return core.WebViewAvailable()
}
func WindowByID(id int) *Window {
	return core.WindowByID(id)
}
func Windows() []*Window {
	return core.Windows()
}
func WriteTypeScript(path string) error {
	return core.WriteTypeScript(path)
}
