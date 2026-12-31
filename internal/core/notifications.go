package core

import (
	"cmp"
	"context"
	"slices"
	"sync"

	"src.solsynth.dev/islandui/iuf/internal/platform"
)

// NotificationOptions configures a desktop notification.
type NotificationOptions struct {
	// ID identifies the notification: App.OnNotificationClick and
	// App.OnNotificationAction receive it, also after the app has quit and
	// been launched again, and showing a notification with the ID of one
	// still shown replaces that one.
	// Empty gives it an ID of its own.
	ID       string
	Title    string
	Subtitle string
	Body     string
	// Silent suppresses the notification sound.
	Silent bool
	// Level is how much the notification interrupts the user: the default,
	// NotificationActive, shows a banner and plays the sound;
	// NotificationPassive puts it straight into the system's notification
	// history, with no banner and no sound, where the platform has such a
	// mode. See NotificationLevel for what each platform does.
	Level NotificationLevel
	// Group gathers the notifications that share it in one stack of
	// Notification Center (macOS), such as the messages of a conversation.
	// Empty leaves them in the app's.
	Group string
	// Image is an encoded image, PNG or JPEG, that the notification shows
	// with its text, such as the cover of the track that started playing:
	// an attachment on macOS, whose thumbnail grows as the notification
	// expands, the notification's image on Linux, and the balloon's large
	// icon on Windows. An image the system cannot decode leaves the
	// notification without one. IUF does not fetch remote images.
	// NewNotification copies it.
	Image []byte
	// Sender describes the sender of an incoming direct message. macOS 12+
	// can show its avatar with the app's small icon when the signed app has
	// the Communication Notifications capability. Otherwise, or if preparing
	// the communication fails, it shows the ordinary notification.
	// Other platforms ignore Sender. NewNotification copies it and Avatar.
	Sender *NotificationSender
	// Actions are buttons on the notification, such as "Mark as read",
	// in their order. The user's tap of one reaches the notification's
	// OnAction and App.OnNotificationAction with the action's ID, removes
	// the notification, and is no click: OnClick does not hear it. macOS
	// shows them as the notification's buttons, through a category that
	// IUF registers for each set of actions before it adds the first
	// notification with the set. Linux gives them to the desktop's
	// notification service, which shows them as buttons where it can.
	// iOS shows them as macOS does, with categories of the same names.
	// Android adds them to the notification as its action buttons.
	// Windows, whose notification-area balloons have no buttons, and
	// browsers ignore them.
	//
	// NewNotification copies them, leaves out an action whose ID or Title
	// is empty or whose ID an earlier one has, and keeps the first 3 of
	// the rest, as phones show no more.
	Actions []NotificationAction
}

// maxNotificationActions is the number of actions a notification keeps,
// Android's limit.
const maxNotificationActions = 3

// NotificationAction is a button on a notification
// (NotificationOptions.Actions).
type NotificationAction struct {
	// ID is what Notification.OnAction and App.OnNotificationAction
	// receive when the user taps the action.
	ID string
	// Title is the button's label.
	Title string
	// Foreground marks an action that opens the app, as a click does.
	// Without it the action is for the app to do in the background, such
	// as marking a message read. macOS activates the app for it, and
	// launches an app that is not running for any action. On Linux the
	// app's listener presents its window, as for a click, with the
	// activation token the notification service gave the tap, which the
	// listener of a background action does not get. iOS and Android open
	// the app for a Foreground action; for another one they start an app
	// that is not running in the background, without showing it, and may
	// end it soon after the listeners ran: work that takes longer holds
	// Power.KeepRunning, from the listener, as Android lets an app start
	// its foreground service right after the user tapped its notification.
	Foreground bool
	// Destructive marks an action that deletes or cannot be undone, for
	// the systems that show such buttons apart: macOS and iOS show its
	// title in red. Linux and Android ignore it.
	Destructive bool
}

// NotificationLevel is how much a notification interrupts the user, as
// macOS's interruption levels.
//
// macOS 12+ and iOS 15+ give it to the notification as its
// interruptionLevel, and older versions ignore it. Android posts a passive
// notification to a channel of minimum importance, in the notification
// shade only, with no icon in the status bar, no sound and no pop-up, and
// a time-sensitive one as an active one. Windows has no history-only mode
// for its notification-area balloons, which it shows as toasts: a passive
// notification is shown as an ordinary one without sound (as Silent), its
// toast still pops up, and a time-sensitive one is shown as an active one.
// Linux ignores the level.
type NotificationLevel int

const (
	// NotificationActive is the default: the notification shows a banner
	// and plays its sound (unless Silent), and waits in the system's
	// notification history.
	NotificationActive NotificationLevel = iota
	// NotificationPassive puts the notification straight into the
	// notification history, with no banner and no sound, also while the
	// app is in the foreground: Notification Center on macOS and iOS, the
	// notification shade on Android. It suits an app that already alerted
	// the user in its own window, as a tray app's panel, and keeps the
	// event for a user who was away. Windows still shows it, silent (see
	// NotificationLevel).
	NotificationPassive
	// NotificationTimeSensitive asks macOS and iOS to show the
	// notification at once, through a Focus that allows time-sensitive
	// notifications, and keep it on screen longer. The app needs the
	// com.apple.developer.usernotifications.time-sensitive entitlement
	// (Time Sensitive Notifications in Xcode's capabilities); without it
	// the system does not treat the notification as time-sensitive. Other
	// platforms show it as an active one.
	NotificationTimeSensitive
)

// NotificationSender is the sender of an incoming direct message.
type NotificationSender struct {
	// ID is a stable identifier for the person in the app.
	ID string
	// Name is the display name; empty uses the notification's Title.
	Name string
	// Avatar is an encoded image, such as PNG or JPEG. An empty ID or Avatar
	// leaves the notification ordinary. IUF does not fetch remote images.
	Avatar []byte
}

// Notification is a desktop notification.
type Notification struct {
	id       string
	opts     NotificationOptions
	onClick  listeners[func()]
	onAction listeners[func(string)]
}

var notifications struct {
	sync.Mutex
	byID map[string]*Notification
}

// NotificationsSupported reports whether desktop notifications can be
// shown. On macOS they require a packaged app, which `iuf dev` and
// `iuf build` produce.
func NotificationsSupported() bool {
	needsApp("NotificationsSupported")
	return onMainValue(func() bool { return backend().NotificationsSupported() })
}

// NotificationSendersSupported reports whether the running app can display
// sender avatars via NotificationOptions.Sender (macOS communication
// notifications). It is read-only and never requests permission or shows a
// notification. On platforms without communication notifications it returns
// false.
func NotificationSendersSupported() bool {
	needsApp("NotificationSendersSupported")
	return onMainValue(func() bool {
		b := backend()
		if sb, ok := b.(interface{ NotificationSendersSupported() bool }); ok {
			return sb.NotificationSendersSupported()
		}
		return notificationSendersSupported(b)
	})
}

// WebViewAvailable reports whether the system webview is there, and so
// whether a window showing a web page can work: WKWebView on macOS,
// WebKitGTK on Linux, the WebView2 Runtime on Windows. A window showing
// native UI (WindowOptions.Content) needs none, so an app whose windows all
// do runs without one, and this reports false in browsers, which show
// native UI only.
//
// Ask before creating the first window showing a page, as NewWindow panics
// when the platform has no webview. It may be called from any goroutine,
// also in main before App.Run:
//
//	iuf.App.WhenReady(func() {
//		if iuf.WebViewAvailable() {
//			iuf.NewWindow(iuf.WindowOptions{URL: "/"})
//		} else {
//			iuf.NewWindow(iuf.WindowOptions{Content: ui.View(offlineView)})
//		}
//	})
//
// It looks for the runtime without starting it: on Windows for the
// WebView2 Runtime or a WebView2Loader.dll next to the executable, on
// Linux by loading WebKitGTK. A runtime that is there but broken still
// reports true; the window then reports calls that need its page as
// failed. Once a window showing a page started the runtime, it reports
// whether that worked. A Windows app built with the tag iuf_nowebview,
// which leaves WebView2 out, reports false.
func WebViewAvailable() bool { return backend().WebViewAvailable() }

var notificationImagesOnce, notificationActionsOnce sync.Once

// NewNotification creates a notification; call Show to display it.
func NewNotification(opts NotificationOptions) *Notification {
	id := opts.ID
	if id == "" {
		// Unique across runs too, as notifications outlive them.
		id = "iuf-" + randomText()
	}
	opts.Image = slices.Clone(opts.Image)
	if len(opts.Image) > 0 {
		notificationImagesOnce.Do(linkNotificationImages)
	}
	if opts.Sender != nil {
		sender := *opts.Sender
		sender.Name = cmp.Or(sender.Name, opts.Title)
		sender.Avatar = slices.Clone(sender.Avatar)
		opts.Sender = &sender
		enableNotificationSenders()
	}
	opts.Actions = notificationActions(opts.Actions)
	if len(opts.Actions) > 0 {
		notificationActionsOnce.Do(linkNotificationActions)
	}
	return &Notification{id: id, opts: opts}
}

// notificationActions returns a copy of actions without those whose ID or
// Title is empty or whose ID an earlier one has, the first
// maxNotificationActions of them.
func notificationActions(actions []NotificationAction) []NotificationAction {
	var out []NotificationAction
	for _, a := range actions {
		if len(out) == maxNotificationActions {
			break
		}
		if a.ID == "" || a.Title == "" || slices.ContainsFunc(out, func(b NotificationAction) bool { return b.ID == a.ID }) {
			continue
		}
		out = append(out, a)
	}
	return out
}

// ID returns the notification's ID: NotificationOptions.ID, or the one it
// was given.
func (n *Notification) ID() string { return n.id }

// ErrNotificationsDenied is returned by Notification.Show when the user has
// not allowed the app to show notifications (macOS).
var ErrNotificationsDenied = platform.ErrNotificationsDenied

// Show displays the notification, and returns once the system has it. On
// macOS the first notification asks the user whether to allow them, and
// Show waits for the answer; it returns ErrNotificationsDenied when they
// are not allowed.
func (n *Notification) Show() error {
	return n.ShowContext(context.Background())
}

// ShowContext is Show with a cancellable delivery wait. Cancellation stops
// waiting for authorization and removes an undelivered notification. The
// context governs delivery only; a successfully shown notification stays.
func (n *Notification) ShowContext(ctx context.Context) error {
	needsApp("Notification.Show")
	if err := ctx.Err(); err != nil {
		return err
	}
	notifications.Lock()
	if notifications.byID == nil {
		notifications.byID = map[string]*Notification{}
	}
	previous, shown := notifications.byID[n.id]
	notifications.byID[n.id] = n
	notifications.Unlock()
	ch := make(chan error, 1)
	var completeOnce sync.Once
	canceled := false
	complete := func(err error, fromContext bool) {
		completeOnce.Do(func() {
			canceled = fromContext
			deliver(ch, err)
		})
	}
	stop := context.AfterFunc(ctx, func() { complete(ctx.Err(), true) })
	defer stop()
	show := func() {
		if ctx.Err() != nil {
			complete(ctx.Err(), true)
			return
		}
		note := &platform.Notification{
			ID:       n.id,
			Title:    n.opts.Title,
			Subtitle: n.opts.Subtitle,
			Body:     n.opts.Body,
			Silent:   n.opts.Silent,
			Level:    platform.NotificationLevel(n.opts.Level),
			Group:    n.opts.Group,
			Image:    n.opts.Image,
		}
		if s := n.opts.Sender; s != nil {
			note.Sender = &platform.NotificationSender{ID: s.ID, Name: s.Name, Avatar: s.Avatar}
		}
		for _, a := range n.opts.Actions {
			note.Actions = append(note.Actions, platform.NotificationAction(a))
		}
		backend().ShowNotification(note, func(err error) {
			complete(err, false)
			if canceled {
				// An authorization answer can arrive after cancellation.
				// Do not remove a newer notification sharing this ID.
				postMain(func() {
					notifications.Lock()
					current := notifications.byID[n.id]
					notifications.Unlock()
					if current == nil || current == n || current == previous {
						backend().RemoveNotification(n.id)
					}
				})
			}
		})
	}
	if isMainThread() {
		show()
	} else if !postMain(show) {
		complete(errLoopStopped, false)
	}
	err := await(ch)
	if err != nil {
		// Nothing will be clicked.
		notifications.Lock()
		if notifications.byID[n.id] == n {
			if shown {
				notifications.byID[n.id] = previous
			} else {
				delete(notifications.byID, n.id)
			}
		}
		notifications.Unlock()
	}
	return err
}

// Close removes the notification, unless another one sharing its ID is
// shown: then that one replaced this one, which is already gone, and
// closing must not remove the replacement. A notification with the ID of
// one an earlier run showed, which no notification of this run holds,
// removes that one.
func (n *Notification) Close() {
	notifications.Lock()
	if current := notifications.byID[n.id]; current != nil && current != n {
		notifications.Unlock()
		return
	}
	delete(notifications.byID, n.id)
	notifications.Unlock()
	onMain(func() {
		// A replacement shown since this Close posted may own the
		// ID by now: remove only if none does, as the cancellation
		// cleanup in Show does.
		notifications.Lock()
		replaced := notifications.byID[n.id] != nil
		notifications.Unlock()
		if !replaced {
			backend().RemoveNotification(n.id)
		}
	})
}

// ClearNotifications removes the app's notifications, on macOS those of
// earlier runs left in Notification Center too. An app calls it as it
// comes to the front, so that what the user has seen in the app does not
// wait there:
//
//	iuf.App.OnDidBecomeActive(func() { iuf.ClearNotifications() })
func ClearNotifications() {
	notifications.Lock()
	clear(notifications.byID)
	notifications.Unlock()
	onMain(func() { backend().RemoveAllNotifications() })
}

// OnClick is called when the user clicks the notification.
func (n *Notification) OnClick(fn func()) (off func()) { return n.onClick.add(fn, false) }

// OnAction is called with the ID of the action
// (NotificationOptions.Actions) the user taps on the notification, which
// is gone then: the system removed it, or IUF did.
func (n *Notification) OnAction(fn func(action string)) (off func()) {
	return n.onAction.add(fn, false)
}

// notificationAction reports the user's tap of an action: the
// notification is gone, and a Notification showing its ID again is a new
// one, which Close of this one must not remove.
func notificationAction(id, action string) {
	notifications.Lock()
	n := notifications.byID[id]
	delete(notifications.byID, id)
	notifications.Unlock()
	if n != nil {
		fire1(&n.onAction, action)
	}
	for _, fn := range App.onNotificationAction.snapshot() {
		fn(id, action)
	}
}

func notificationClicked(id string) {
	notifications.Lock()
	n := notifications.byID[id]
	notifications.Unlock()
	if n != nil {
		fire(&n.onClick)
	}
	fire1(&App.onNotificationClick, id)
}
