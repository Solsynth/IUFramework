# Lightbox

`iui.Lightbox` shows a state's items over the whole window: a near-black
stage with a picture that zooms, pans, turns and swipes between items, or a
video that plays with transport controls. The top bar names the item, the
counter and its meta; the edges move between items; Escape, the arrows,
+/-, R, 0 and Space work from the keyboard. Closing sets the state to nil.

```go
items := []iui.LightboxItem{{
    URL:      pictureURL,
    Title:    "sunset.jpg",
    Blurhash: hash,
    Meta:     "Image · 1.2 MB",
    Hero:     heroTag, // a ui.Hero tag on the thumbnail that was clicked
}}
state.Set(&iui.LightboxState{Items: items, Index: 0})
iui.Lightbox(state, iui.LightboxOptions{
    Labels: iui.LightboxLabels{Close: "Close", Image: "Image", Video: "Video"},
})
```

## Videos

Set `Video` on an item to make it a video instead of a picture. The
Lightbox opens the player when the item becomes current, closes it when the
item is left, and shows the video fitted in the stage with a play/pause
button, a seek bar, the time and a mute button. `Thumbnail` is the picture
shown while the player loads or when it fails, and `Width`/`Height` size the
fitted box (16:9 when unknown).

```go
items = append(items, iui.LightboxItem{
    Title:     "clip.mp4",
    Width:     1920,
    Height:    1080,
    Meta:      "Video · 11 MB",
    Thumbnail: thumbnailURL,
    Hero:      heroTag,
    Video: func() (*ui.VideoPlayer, error) {
        return video.OpenURL(videoURL) // package ui/video, the system's engine
    },
})
```

`LightboxLabels` names the video controls: `Video`, `Play`, `Pause`, `Mute`,
`Unmute`, `Seek` and `VideoFailed`.

## Original quality

Set `Original` on a picture item to offer the original-quality file beside
the compressed preview `URL`. The bottom pill then shows a quality toggle:
while the compressed picture shows it reads "Original quality — HD" with the
HD glyph, and once pressed the original loads over it, keeping the preview
visible until the original arrives; the button then reads "Compressed
quality — SD" with the SD glyph and pressing it returns to the preview. The
toggle resets to the compressed picture whenever the viewer moves to another
item. `LightboxLabels.OriginalQuality` and `CompressedQuality` name the two
directions (`"Original quality — HD"` and `"Compressed quality — SD"` by
default).

```go
items = append(items, iui.LightboxItem{
    URL:      compressedURL, // /drive/files/:id
    Original: originalURL,   // /drive/files/:id?original=true
    Title:    "sunset.jpg",
})
```

## Lazy galleries

A long gallery can skip `Items` and give `LightboxState` a `Count` and a
`Load` function instead. The Lightbox builds the current item and its
neighbours on demand, preloads only those pictures, and drops the items it
has left behind, so opening a room with hundreds of pictures does not build
or download them all at once.

```go
state.Set(&iui.LightboxState{
    Index: start,
    Count: int(statuses),
    Load:  func(i int) iui.LightboxItem { return buildItem(statuses[i]) },
})
```

## Following navigation

Set `OnNavigate` to run whenever the arrows, a swipe or a click moves the
Lightbox to another item. It receives the new index, so the app can keep
something in step, as a chat timeline scrolling to the message whose media
is showing.

```go
iui.Lightbox(state, iui.LightboxOptions{
    Labels:     lightboxLabels,
    OnNavigate: func(index int) { /* follow item index */ },
})
```
