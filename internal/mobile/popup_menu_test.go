package mobile

import (
	"bytes"
	"testing"

	"src.solsynth.dev/islandui/iuf/internal/mobile/wire"
	"src.solsynth.dev/islandui/iuf/internal/platform"
)

func TestEncodeMenu(t *testing.T) {
	icon := &platform.MenuIcon{PNG: []byte{0x89, 0x50, 0x4e, 0x47}, Template: true}
	m := &platform.Menu{
		Items: []*platform.MenuItem{
			{ID: 1, Type: platform.MenuItemNormal, Label: "Reply", Subtitle: "To post", Enabled: true, Visible: true, Icon: icon},
			{ID: 2, Type: platform.MenuItemNormal, Label: "Hidden", Enabled: true, Visible: false},
			{Type: platform.MenuItemSeparator, Visible: true},
			{
				ID: 3, Type: platform.MenuItemSubmenu, Label: "More", Enabled: true, Visible: true,
				Submenu: &platform.Menu{
					Items: []*platform.MenuItem{
						{ID: 4, Type: platform.MenuItemCheckbox, Label: "Pin", Enabled: false, Visible: true, Checked: true},
					},
				},
			},
		},
	}

	var w wire.Writer
	encodeMenu(&w, m)
	r := wire.Reader{Buf: w.Buf}

	if got := r.Int(); got != 3 {
		t.Fatalf("root count = %d, want 3", got)
	}

	// Item 1: action
	if got := r.Int(); got != 1 {
		t.Fatalf("item 0 kind = %d, want 1", got)
	}
	if id, label, sub, enabled, checked, png, tmpl := r.Int(), r.String(), r.String(), r.Bool(), r.Bool(), r.Bytes(), r.Bool(); id != 1 || label != "Reply" || sub != "To post" || !enabled || checked || !bytes.Equal(png, icon.PNG) || !tmpl {
		t.Fatalf("item 0 mismatch: id=%d label=%q sub=%q enabled=%v checked=%v png=%x tmpl=%v", id, label, sub, enabled, checked, png, tmpl)
	}

	// Item 2: separator
	if got := r.Int(); got != 0 {
		t.Fatalf("item 1 kind = %d, want 0", got)
	}

	// Item 3: submenu
	if got := r.Int(); got != 2 {
		t.Fatalf("item 2 kind = %d, want 2", got)
	}
	if label, sub, enabled, png, tmpl := r.String(), r.String(), r.Bool(), r.Bytes(), r.Bool(); label != "More" || sub != "" || !enabled || len(png) != 0 || tmpl {
		t.Fatalf("submenu mismatch: label=%q sub=%q enabled=%v png=%x tmpl=%v", label, sub, enabled, png, tmpl)
	}
	if got := r.Int(); got != 1 {
		t.Fatalf("submenu count = %d, want 1", got)
	}
	if got := r.Int(); got != 1 {
		t.Fatalf("subitem 0 kind = %d, want 1", got)
	}
	if id, label, sub, enabled, checked, png, tmpl := r.Int(), r.String(), r.String(), r.Bool(), r.Bool(), r.Bytes(), r.Bool(); id != 4 || label != "Pin" || sub != "" || enabled || !checked || len(png) != 0 || tmpl {
		t.Fatalf("subitem 0 mismatch: id=%d label=%q sub=%q enabled=%v checked=%v png=%x tmpl=%v", id, label, sub, enabled, checked, png, tmpl)
	}
	if r.Err != nil || len(r.Buf) != 0 {
		t.Fatalf("unexpected reader state: err=%v remaining=%d", r.Err, len(r.Buf))
	}
}
