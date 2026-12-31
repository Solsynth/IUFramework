package netimage

import (
	"context"

	"src.solsynth.dev/islandui/iuf/ui"
)

// Resolver returns a LoadImage function for package ui/markdown, so pictures
// in Markdown share this package's cache, disk, limits and download order:
//
//	md := &markdown.Options{LoadImage: netimage.Resolver(1600)}
//
// It loads the picture at url and waits for it, giving up with ctx's error
// when ctx is canceled. maxSide bounds the longest side of the bitmap kept,
// as in Load; 0 keeps the default.
func Resolver(maxSide int) func(ctx context.Context, url string) (ui.ImageSource, error) {
	k := side(maxSide)
	return func(ctx context.Context, url string) (ui.ImageSource, error) {
		return shared.resolve(ctx, url, k)
	}
}

// resolve waits for the picture at url, which it starts bringing if it is
// not there yet, until it comes, fails or ctx is done.
func (m *cache) resolve(ctx context.Context, url string, side int) (ui.ImageSource, error) {
	ch := make(chan struct{}, 1)
	w := &waiter{fn: func() {
		select {
		case ch <- struct{}{}:
		default:
		}
	}}
	defer m.leave(url, side, w)
	for {
		src, _, err := m.request(url, side, w)
		if src != nil {
			return src, nil
		}
		if err != nil {
			return nil, err
		}
		select {
		case <-ch:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}
