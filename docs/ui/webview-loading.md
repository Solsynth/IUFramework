# Web view loading overlay (`blueprints/iui`)

`iui.WebViewLoadingOverlay` covers an embedded web view while its document
loads, matching Solian's `WebViewLoadingOverlay`: an opaque theme surface with
the page icon in a 52 DIP tonal tile, the site title, a 220 DIP linear
progress bar, and the status line with the rounded percentage. The caller owns
visibility (`ui.Show`) and an indeterminate load uses a negative or nil
progress, which slides a segment across the bar.

```go
ui.Show(func() bool { return loading.Get() }, func() {
	iui.WebViewLoadingOverlay(iui.WebViewLoadingOptions{
		Icon:        iui.FilledGlyphIcon(icons.MaterialArticle),
		Title:       host,
		StatusLabel: locales.Loading(),
		Progress:    progress.Get, // 0..1, negative for indeterminate, nil too
		Label:       locales.Loading(),
	})
})
```

`Progress` is read reactively, so binding a `*ui.Animated` or signal updates
the bar and the percentage without rebuilding the component. The overlay
occupies its container and centres a 280 DIP column, so place it in the same
`Stack` or box that holds `ui.SurfaceView(webView)`.
