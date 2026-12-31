//go:build !android && !ios && !js

package mobile

import (
	"os"
	"os/exec"
	"slices"
	"testing"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/internal/appbackend"
	"src.solsynth.dev/islandui/iuf/internal/mobile/wire"
	"src.solsynth.dev/islandui/iuf/internal/wait"
)

// A dialog in a ready callback used to consume the launch share before
// the listener was installed. Each process can run App.Run only once.
func TestOpenShare(t *testing.T) {
	callback := os.Getenv("IUF_TEST_SHARE_DIALOG")
	if callback == "" {
		for _, name := range []string{"OnReady", "WhenReady"} {
			t.Run(name, func(t *testing.T) {
				cmd := exec.CommandContext(wait.Context(t), os.Args[0], "-test.run=^TestOpenShare$")
				cmd.Env = append(os.Environ(), "IUF_TEST_SHARE_DIALOG="+name)
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%v\n%s", err, out)
				}
			})
		}
		return
	}

	h := newFakeHost(t)
	theHost = h
	h.answer = func(op uint64, r *wire.Reader) []byte {
		if op == wire.CallMessageBox {
			deliver(encodeEvent(func(w *wire.Writer) {
				w.Uvarint(wire.EventMessageBoxResult)
				w.Int(r.Int())
				w.Int(0)
			}), true)
		}
		return nil
	}
	share := func(text, url string) {
		deliver(encodeEvent(func(w *wire.Writer) {
			w.Uvarint(wire.EventOpenShare)
			w.String(text)
			w.String(url)
		}), true)
	}
	share("title", "https://example.com")
	h.b = New()
	appbackend.Once.Do(func() { appbackend.Backend = h.b })
	dialog := func() {
		if _, err := iuf.Dialog.Message(iuf.MessageOptions{Message: "Welcome", Buttons: []string{"OK"}}); err != nil {
			t.Error(err)
		}
	}
	if callback == "OnReady" {
		iuf.App.OnReady(dialog)
	} else {
		iuf.App.WhenReady(dialog)
	}
	remove := iuf.App.OnOpenShare(func(iuf.IncomingShare) { t.Error("removed listener called") })
	remove()
	var got []iuf.IncomingShare
	iuf.App.OnOpenShare(func(s iuf.IncomingShare) {
		if !h.b.IsMainThread() {
			t.Error("share off the main thread")
		}
		got = append(got, s)
	})
	var once []string
	off := iuf.App.OnOpenShare(func(s iuf.IncomingShare) { once = append(once, s.Text) })
	iuf.App.OnOpenURL(func(url string) { t.Errorf("unexpected URL %q", url) })
	var files []string
	iuf.App.OnOpenFile(func(path string) {
		files = append(files, path)
		h.b.Quit()
	})
	iuf.App.WhenReady(func() {
		off()
		share("caption", "")
		share("caption", "")
		deliver(encodeEvent(func(w *wire.Writer) {
			w.Uvarint(wire.EventOpenURLs)
			w.Strings([]string{"file:///cache/shared/a%20b.txt"})
		}), true)
	})
	if err := iuf.App.Run(); err != nil {
		t.Fatal(err)
	}
	want := []iuf.IncomingShare{{Text: "title", URL: "https://example.com"}, {Text: "caption"}, {Text: "caption"}}
	if !slices.Equal(got, want) || !slices.Equal(once, []string{"title"}) || !slices.Equal(files, []string{"/cache/shared/a b.txt"}) {
		t.Fatalf("shares %+v, before removal %q, files %q", got, once, files)
	}
}
