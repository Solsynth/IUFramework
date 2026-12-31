# Utility classes (tw)

Package `tw` is a Tailwind-like utility class system for IUF: one class
list becomes IUF style attributes, measured with IUF's own metrics and
colored with its theme palette.

```go
ui.Column().Style(tw.Attrs("p-4 gap-2")).Children(func() {
	ui.Text("Title").Style(tw.Attrs("text-lg font-semibold"))
	ui.Text("Muted").Style(tw.Attrs("text-sm text-muted"))
})
```

In TSX, host elements take `class` (or `className`):

```tsx
<Column class="w-full h-full items-center justify-center gap-4 p-4">
  <Text class="text-5xl font-bold">{count()}</Text>
  <Button class="px-3 py-1" onClick={inc}>+</Button>
</Column>
```

`tw.Attrs(classes)` parses once and caches the bundle; `tw.Parse(classes)`
returns the attribute and an error for the first unknown or malformed
class; `tw.Apply(el, classes)` is `el.Style(tw.Attrs(classes))`. In TSX,
`class`/`className` is applied before `style`, so an inline style object
wins over a class (and both update when a signal they read changes).

## Metrics

The scales come from IUF's default theme (`ui.LightTheme()`), not from
CSS units:

- **Spacing**: one step is `Theme.Spacing` (4 DIPs by default). `p-4` is
  `4 × 4 = 16` DIPs; the same scale sizes `m-*`, `gap-*`, `w-*`, `h-*`,
  `top-*` and the rest. `px` is 1 DIP fixed.
- **Radius**: the scale is anchored at `Theme.Radius` (6): `rounded-sm`
  is `R-4` (2), `rounded` is `R-2` (4), `rounded-md` is `R` (6),
  `rounded-lg` is `R+2` (8), `xl` is `R+6` (12), `2xl` is `R+10` (16),
  `3xl` is `R+18` (24), `full` is a large radius.
- **Font size**: text sizes are multiples of `Theme.FontSize` (the
  system's interface text size: 13 on macOS, 14 elsewhere): `text-xs`
  `0.75×`, `sm` `0.875×`, `base` `1×`, `lg` `1.125×`, `xl` `1.25×`,
  `2xl` `1.5×`, `3xl` `1.875×`, `4xl` `2.25×`, `5xl` `3×`, `6xl` `3.75×`,
  `7xl` `4.5×`, `8xl` `6×`, `9xl` `8×`. `max-w-xs…7xl` are the usual
  container widths in multiples of `FontSize` (`max-w-md` is `28 ×`
  `FontSize`).
- **Colors**: IUF's `style.Palette` tokens, so they follow the window's
  light or dark theme: `background`, `surface`, `surface-hover`,
  `surface-pressed`, `border`, `border-strong`, `text`, `muted`,
  `accent`, `accent-hover`, `accent-pressed`, `accent-text`, `danger`,
  `warning`, `success`, `selection`, `focus`, `scrollbar`, `inverse`,
  `inverse-text`, `menu-highlight`, `menu-highlight-text`; aliases
  `primary`/`primary-hover`/`primary-pressed`/`on-primary`/`on-accent`,
  `fg`, `text-muted`, `destructive`; plus `white`, `black`,
  `transparent`. An opacity modifier divides the alpha:
  `bg-accent/50`. Arbitrary colors: `bg-[#rrggbb]`, `text-[#rrggbb]`.
- `tw.Spacing`, `tw.Radius` and `tw.FontSize` are the exported metrics;
  an app that wants another scale may set them before parsing classes.

Utilities are constants, as `Element.Style`'s are: a class stays as set
when the theme's Spacing or Radius changes, and state variants
(`hover:`, `disabled:`, …) work because IUF states require constants.

## Utilities

- **Display and flex**: `flex`, `grid`, `block`, `inline-block`,
  `inline-flex`, `contents` (no-ops: every IUF box is a flex container);
  `flex-row`, `flex-col`, `flex-row-reverse`, `flex-col-reverse`;
  `flex-wrap`, `flex-nowrap`, `flex-wrap-reverse`; `flex-1`, `flex-auto`,
  `flex-initial`, `flex-none`; `grow`, `grow-<n>`, `shrink`, `shrink-<n>`,
  `shrink-0`; `basis-<length>`.
- **Alignment**: `items-start/center/end/stretch/baseline`,
  `justify-start/center/end/between/around/evenly`,
  `self-*`, `content-*`, `justify-items-*`, `justify-self-*`.
- **Spacing**: `p`, `px`, `py`, `pt`, `pr`, `pb`, `pl`, `ps`, `pe`;
  `m`, `mx`, `my`, `mt`, `mr`, `mb`, `ml`, `ms`, `me` (negative
  `-mt-2`; `m-auto`, `mx-auto`, …); `gap`, `gap-x`, `gap-y`. Values:
  numbers on the spacing scale, `px` (1 DIP), `[Npx]`/`[N]` (DIPs).
- **Sizing**: `w-*`, `h-*`, `min-w-*`, `min-h-*`, `max-w-*`, `max-h-*`,
  `size-*`. Length values: numbers (spacing scale), `px`, fractions
  (`w-1/2` → 50%), `full` (fill), `auto`, `fit`, `min` (min-content),
  `max` (max-content), `[Npx]`, `[N%]`, and `max-w-xs…7xl` / `max-w-none`.
- **Position**: `relative`, `absolute`, `sticky`; `inset-*`,
  `inset-x-*`, `inset-y-*`, `top-*`, `right-*`, `bottom-*`, `left-*`,
  `start-*`, `end-*` (negative values allowed).
- **Overflow**: `overflow-visible`, `overflow-hidden`/`overflow-clip`,
  `overflow-auto`/`overflow-scroll`, `overflow-x-auto`,
  `overflow-y-auto`, `overflow-x-hidden`, `overflow-y-hidden`,
  `overflow-both-auto`.
- **Grid**: `grid-cols-<n>`, `grid-rows-<n>` (equal `fr(1)` tracks),
  `col-span-<n>`, `row-span-<n>`.
- **Aspect ratio**: `aspect-square`, `aspect-video`, `aspect-[a/b]`.
- **Borders**: `border` (1 DIP), `border-<0|1|2|4|8>` or
  `border-[Npx]`; side widths `border-t`, `border-r`, `border-b`,
  `border-l`, `border-x`, `border-y` with an optional width
  (`border-t-2`); `border-<color>`; `border-solid`, `border-dashed`.
- **Radius**: `rounded`, `rounded-none`, `rounded-sm|md|lg|xl|2xl|3xl|full`,
  `rounded-[Npx]`; sides and corners `rounded-t|r|b|l|tl|tr|br|bl` with
  an optional size (`rounded-t-lg`).
- **Typography**: `text-xs…9xl`; `text-<color>`; `text-left|center|right|start|end`;
  `font-thin|extralight|light|normal|medium|semibold|bold|extrabold|black`
  and `font-[500]`; `italic`, `not-italic`; `underline`, `line-through`,
  `no-underline`; `leading-none|tight|snug|normal|relaxed|loose`
  (multipliers), `leading-<n>` (fixed DIPs on the spacing scale, as
  Tailwind), `leading-[1.5]` (multiplier); `tracking-tighter|tight|normal|wide|wider|widest`
  (DIPs from `FontSize`) or `tracking-[Npx]`; `truncate` (single line with
  ellipsis), `whitespace-nowrap`, `whitespace-normal`, `line-clamp-<n>`,
  `break-all`, `break-words`.
- **Background and effects**: `bg-<color>`, `opacity-0…100`,
  `opacity-[0.35]`; `shadow`, `shadow-sm|md|lg|xl|2xl|inner|none`;
  `cursor-default|pointer|text|move|grab|grabbing|not-allowed|…`;
  `scale-<n>`, `rotate-<deg>`, `translate-x-<spacing>`,
  `translate-y-<spacing>` (pose transforms; negative allowed for rotate
  and translate).
- **State variants**: prefix any utility with `hover:`, `pressed:`,
  `active:` (alias of pressed), `focus:`, `focused:`, `focus-visible:`,
  `focus-within:`, `disabled:`, `checked:`, `invalid:`, `group-hover:`,
  `group-pressed:`, `group-focus-within:`, `enter:`, `exit:`. Only one
  variant per class: `<Column class="p-4 hover:bg-surface-hover" />`.

## Limitations

- No responsive breakpoints: IUF has no media queries in styles; branch
  in Go or TSX and change `class` instead.
- No child combinators (`space-x-*`, `divide-*`, `*:`); use `gap` on the
  parent or style the children.
- No `dark:` variant; Palette tokens already follow the theme, and
  `s.LightDark` makes pairs in Go.
- Transitions and animations are IUF's own (`ui.Animate`, transitions);
  there are no `transition-*`/`animate-*` utility classes.
- Unknown classes are errors (`Parse`) or panics (`Attrs`), not silently
  ignored as in Tailwind; check class lists in tests.
