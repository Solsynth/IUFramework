# Typing dots

`iui.TypingDots` paints the three bouncing dots of a chat typing indicator:
a 1.2 second loop where each dot rises, grows and brightens in turn, as
Solian's chat input shows while someone is typing.

```go
ui.Row().Style(s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6))).Children(func() {
    iui.TypingDots(iui.TypingDotsOptions{Color: iui.Dim})
    ui.Text("Alice is typing").Style(s.Of(s.TextColor(iui.Dim), s.FontSize(11.5)))
})
```

The dots are 28 by 12 DIPs; `Style` may override the box, and the dots
center in it. It costs only its painting while it shows, asking for the
next frame without running a binding or laying anything out. While the
desktop asks for less motion, it rests at three quiet dots.

- `Color style.Color` — dot color (`Dim` default);
- `Uploading bool` — the upload variant: larger dots that bob higher;
- `Label string` — accessible name; leave empty when nearby text already
  says who is typing.

Showing and hiding the indicator belongs to the caller, as a `ui.Show` with
`s.Enter`/`s.Exit` opacity and an `ui.Animate` transition.
