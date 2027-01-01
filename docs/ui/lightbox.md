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
