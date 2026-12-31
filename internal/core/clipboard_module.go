package core

import (
	"bytes"
	"image/png"

	"src.solsynth.dev/islandui/iuf/transfer"
)

// ClipboardModule reads and writes the system clipboard.
type ClipboardModule struct{}

// Clipboard is the system clipboard.
var Clipboard ClipboardModule

// ReadText returns the plain text on the clipboard.
// On Windows it converts CRLF line endings to LF. Read(transfer.Text)
// preserves the original bytes of a registered text/plain representation.
func (ClipboardModule) ReadText() string {
	needsApp("Clipboard.ReadText")
	return clipboardNativeValue(func() string { return backend().Clipboard().ReadText() })
}

// WriteText puts plain text on the clipboard.
func (c ClipboardModule) WriteText(text string) {
	needsApp("Clipboard.WriteText")
	_ = c.Write(transfer.TextData(text))
}

// ReadHTML returns the HTML on the clipboard.
func (ClipboardModule) ReadHTML() string {
	needsApp("Clipboard.ReadHTML")
	return clipboardNativeValue(func() string { return backend().Clipboard().ReadHTML() })
}

// WriteHTML puts HTML on the clipboard.
func (c ClipboardModule) WriteHTML(markup string) {
	needsApp("Clipboard.WriteHTML")
	_ = c.Write(transfer.New(transfer.NewItem(transfer.Bytes(transfer.HTML, []byte(markup)), transfer.Bytes(transfer.Text, []byte(markup)))))
}

// ReadImage returns the image on the clipboard as PNG, or nil.
func (ClipboardModule) ReadImage() []byte {
	needsApp("Clipboard.ReadImage")
	return clipboardNativeValue(func() []byte { return backend().Clipboard().ReadImage() })
}

// WriteImage puts a PNG image on the clipboard.
func (c ClipboardModule) WriteImage(data []byte) error {
	needsApp("Clipboard.WriteImage")
	if _, err := png.Decode(bytes.NewReader(data)); err != nil {
		return err
	}
	return c.Write(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, data))))
}

// Clear empties the clipboard.
func (ClipboardModule) Clear() {
	needsApp("Clipboard.Clear")
	onMain(func() {
		if !clipboardProviding && !clipboardStopped {
			withClipboardOperation(func() { backend().Clipboard().Clear() })
		}
	})
}

// AvailableFormats lists the formats (MIME types or platform types) on the
// clipboard.
func (ClipboardModule) AvailableFormats() []string {
	needsApp("Clipboard.AvailableFormats")
	return clipboardNativeValue(func() []string { return backend().Clipboard().AvailableFormats() })
}
