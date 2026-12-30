# Chat themes

A theme sets the look of the OBS chat page: fonts, sizes, colors, row style, and effects. It is one JSON file. The overlay page has no themes.

The Browser Source picks a theme by query:

```text
http://127.0.0.1:8080/obs/chat?theme=try-to-play-dark-1440
```

No `theme` query, or an unknown name, uses `default`. Other query parameters are on [Chat URL](Chat-URL).

## Built-in themes

| Theme | Look | Use it when |
|---|---|---|
| `default` | The classic look: frosted rows, avatars, one purple name color, 16px text | You want the chat as it always was |
| `try-to-play-dark-1080` | Manrope, warm colors, no row panel, no avatars, a name color per viewer | Your OBS canvas is 1920×1080 |
| `try-to-play-dark-1440` | Same look with larger text and badges | Your OBS canvas is 2560×1440 |

One theme file targets one canvas size. The two `try-to-play-dark` files differ only in sizes. Pick the one that matches the **Base (Canvas) Resolution** in OBS **Settings → Video**.

The `try-to-play-dark` themes have no row background and a transparent page, so the chat sits over your stream as is. Add `transparent=0` to put it on the theme's dark page color instead:

```text
http://127.0.0.1:8080/obs/chat?theme=try-to-play-dark-1080&transparent=0
```

## Pick a theme in Configuration

The **Chat theme** card is on **Configuration**. `default` is first.

1. Pick a theme and click **Save changes**. The app restores it on the next launch.
2. The Chat URL on **Home** gets `?theme=<name>`. `default` adds nothing. **Change** next to it opens Configuration.
3. Click **Copy** on Home and paste the URL into the OBS Browser Source.

Your own themes show a `user` marker. A user file with a built-in name shows `user override`.

Click **Refresh** after you add or remove a theme file. **Open themes folder** creates the user `themes/` folder if needed and opens it.

If the saved theme file is gone, the list shows `default` and the Chat URL has no `theme`. The app keeps the saved name, even when you save other settings. Put the file back and click **Refresh** to get it again.

Saving a new theme also switches open chat sources in OBS; there is no URL to edit. A source loaded later gets the picked theme too. To keep one source on its own theme, add `autoupdate=false` to its URL. See [Chat URL](Chat-URL).

## Where your themes and fonts go

Your themes and fonts live next to `config.json`:

| OS | Folder |
|---|---|
| macOS | `~/Library/Application Support/ytmemchat/` |
| Windows | `%AppData%\ytmemchat\` |
| Linux | `~/.config/ytmemchat/` (or `$XDG_CONFIG_HOME/ytmemchat/`) |

Inside it:

```text
ytmemchat/
├── config.json
├── themes/
│   └── my-theme-1080.json
└── fonts/
    └── open-sans/
        ├── font.css
        ├── open-sans-400-latin.woff2
        └── open-sans-700-latin.woff2
```

The app creates empty `themes/` and `fonts/` when it starts. A file in your folder wins over a built-in file with the same name.

The app reads these files on every request, with no cache. After an edit, refresh the Browser Source. You do not need to restart the app.

## Theme file

The theme name is the file name without `.json`. `my-theme-1080.json` is the theme `my-theme-1080`.

Names use only lower-case letters, digits, `.`, `_`, and `-`. They start with a letter or digit and are at most 64 characters. A file such as `My-Theme.json` is not listed.

Every key is optional. A missing or empty key takes the `default` theme value. Unknown keys are ignored.

A full example (this is `try-to-play-dark-1080`):

```json
{
  "fonts": {
    "username": {"family": "Manrope", "weight": 700},
    "message": {"family": "Manrope", "weight": 500},
    "badge": {"family": "Manrope", "weight": 700,
              "letter_spacing": "0.08em", "transform": "uppercase"}
  },
  "sizes": {
    "message": 22,
    "username": 22,
    "badge": 15,
    "line_height": 1.4,
    "message_gap": 10,
    "badge_padding": "2px 8px",
    "badge_radius": 6
  },
  "colors": {
    "message": "#f5ece0",
    "usernames": ["#f2a541", "#ffcf8a", "#c9b8a4", "#f5b968", "#e8ddcf"],
    "roles": {
      "owner": {"name": "#f2a541", "badge_bg": "#f2a541", "badge_text": "#1a0f06"},
      "moderator": {"name": "#ffcf8a", "badge_bg": "#3a2a1e", "badge_text": "#ffcf8a"}
    }
  },
  "row": {"background": "transparent", "padding": 0, "radius": 0},
  "avatar": false,
  "effects": {"text_shadow": "0 2px 6px rgba(0, 0, 0, 0.6)", "enter": "slideUp 0.2s ease-out", "expire_seconds": 0},
  "page": {"background": "#1a0f06", "transparent": true}
}
```

A size given as a number is in pixels: `22` means `22px`. A string is used as written, such as `"1.2em"`. `line_height` as a number stays unitless.

### Keys

| Key | What it sets | Default |
|---|---|---|
| `fonts.username.family` | Author name font family | `Inter` |
| `fonts.username.weight` | Author name weight | `700` |
| `fonts.message.family` | Message font family | `Inter` |
| `fonts.message.weight` | Message weight | `400` |
| `fonts.badge.family` | Owner and moderator badge font family | `Inter` |
| `fonts.badge.weight` | Badge weight | `400` |
| `fonts.badge.letter_spacing` | Badge CSS `letter-spacing` | `normal` |
| `fonts.badge.transform` | Badge CSS `text-transform` | `uppercase` |
| `sizes.message` | Message text size | `16px` |
| `sizes.username` | Author name size | `16px` |
| `sizes.badge` | Badge text size | `0.7em` |
| `sizes.line_height` | Line height | `normal` |
| `sizes.message_gap` | Space between rows | `12px` |
| `sizes.badge_padding` | Badge CSS `padding` | `2px 5px` |
| `sizes.badge_radius` | Badge corner radius | `4px` |
| `colors.message` | Message text color | `#efeff1` |
| `colors.usernames` | List of name colors; each viewer gets one | `["#9147ff"]` |
| `colors.roles.owner.name` | Channel owner name color | `#9147ff` |
| `colors.roles.owner.badge_bg` | Owner badge background | `#ffd700` |
| `colors.roles.owner.badge_text` | Owner badge text | `#000000` |
| `colors.roles.moderator.name` | Moderator name color | `#9147ff` |
| `colors.roles.moderator.badge_bg` | Moderator badge background | `#e91916` |
| `colors.roles.moderator.badge_text` | Moderator badge text | `#efeff1` |
| `row.background` | Row CSS `background`; `transparent` turns the panel off | `rgba(255, 255, 255, 0.2)` |
| `row.padding` | Row padding | `8px` |
| `row.radius` | Row corner radius | `6px` |
| `avatar` | Show the author picture (`true` or `false`) | `true` |
| `effects.text_shadow` | Text CSS `text-shadow`, or `none` | `none` |
| `effects.enter` | Animation for a new row | `slideDown 0.3s ease` |
| `effects.expire_seconds` | Seconds before a row fades out; `0` is never | `0` |
| `page.background` | Page background color when the page is not transparent | `#18181b` |
| `page.transparent` | `true` drops the page background so the scene shows through | `false` |

The `Inter` font is not shipped. If the system has no Inter, text uses the system UI font.

### Name colors

`colors.usernames` is a list. The page picks one color per viewer from a hash of the name, so a viewer keeps the same color. Owner and moderator name colors win over the list. The avatar border uses the first list color.

### Enter animation

`effects.enter` is a CSS animation shorthand: a name, a duration, and an easing. The name must be one of these:

| Name | Motion |
|---|---|
| `slideDown` | Fades in and slides down 10px |
| `slideUp` | Fades in and slides up 8px |
| `fadeIn` | Fades in only |
| `none` | No animation |

Examples: `"slideDown 0.3s ease"`, `"slideUp 0.2s ease-out"`, `"fadeIn 0.5s"`, `"none"`.

### Page background

`page.transparent` decides whether the page has a fill. `page.background` is that fill. The URL can override the theme: `transparent=1` always makes the page transparent, and `transparent=0` always uses `page.background`. See [Chat URL](Chat-URL).

### Expire

`effects.expire_seconds` set to `0` keeps rows until the `cap` limit drops them. Above `0`, each row fades out over 0.4 seconds after that many seconds, then it is removed. Negative values make the theme invalid.

### Value rules

Values go into CSS, so the app checks them. A theme with a bad value does not load, and the page uses `default` instead.

A value may not contain:

- `;`, `{`, `}`, or `<`
- `url(`
- a backslash `\`
- a line break

Each entry in `colors.usernames` is one color. It may not contain a comma, so write `"#f2a541"`, not `"rgb(242, 165, 65)"`. Use hex colors in that list.

A font family may use only letters, digits, spaces, `_`, and `-`.

## Fonts

Fonts are served by the app, so OBS works offline. Google Fonts links are not used. Themes share fonts by family name.

One family is one folder under `fonts/`. The folder name is the family slug: the family in lower case, with spaces turned into `-`.

| Family in the theme | Folder |
|---|---|
| `Manrope` | `fonts/manrope/` |
| `Open Sans` | `fonts/open-sans/` |

The folder holds a `font.css` and the font files. Allowed font files are `.woff2`, `.woff`, `.ttf`, and `.otf`.

`font.css` has `@font-face` rules. Each `url(...)` is the bare file name in the same folder:

```css
@font-face {
  font-family: 'Open Sans';
  font-style: normal;
  font-weight: 400;
  font-display: block;
  src: url(open-sans-400-latin.woff2) format('woff2');
}
@font-face {
  font-family: 'Open Sans';
  font-style: normal;
  font-weight: 700;
  font-display: block;
  src: url(open-sans-700-latin.woff2) format('woff2');
}
```

The `font-family` in `font.css` must match `family` in the theme. If the theme names a family with no folder, text falls back to the system UI font.

The built-in Manrope folder is a working example. It has one variable `woff2` per subset (latin, latin-ext, cyrillic, cyrillic-ext) for weights 500 to 700.

### Lower-case file names

Font file names must be lower case. Use only `a-z`, `0-9`, `.`, `_`, and `-`. The same rule covers the family folder and theme file names.

A file named `Manrope-500-latin.woff2` is never served. Rename it to `manrope-500-latin.woff2`, then fix the `url(...)` in `font.css` to match.

When the app starts, the app log gets a warning for each name the app skips. The warning names the file and the fix:

```text
2026/11/29 18:00:00 WARN theme: name not allowed, not served path=…/ytmemchat/fonts/manrope/Manrope-500-latin.woff2 fix="rename the file in lower case to manrope-500-latin.woff2 and update font.css"
```

## Emoji

Theme fonts have no emoji. Every font list ends with the system color emoji fonts: `Apple Color Emoji`, `Segoe UI Emoji`, and `Noto Color Emoji`. The app ships `Noto Color Emoji`, and every theme loads it, your own themes too.

macOS and Windows use their own emoji font first. The built-in one fills in what the system lacks. Linux needs no extra package.

YouTube's own emoji, such as `:face-blue-smiling:`, are pictures, not characters. The chat page shows the closest standard emoji instead, here 😄. This works in every theme, with or without an API key. `:socialdist:` has no good match, so it stays as text.

Custom channel emoji, such as `:pog:`, also stay as `:name:` text.

## Add your own theme

1. On **Configuration**, click **Open themes folder**.
2. Copy a built-in theme as a start. Save the example above as `my-theme-1080.json`.
3. Change the values you want. Keep the name in lower case.
4. For a new font, make `fonts/<family-slug>/` next to `themes/`. Add `font.css` and the font files with lower-case names.
5. Set `family` in the theme to the font family name.
6. On **Configuration**, click **Refresh**. Pick `my-theme-1080 · user` and click **Save changes**.
7. Open chat sources switch to it. For a new source, copy the Chat URL from **Home**.
8. Send a line from [Test](Test) to see it.

To change a built-in theme, save a file with the same name in your `themes/` folder. Yours wins and shows as `user override`.

## Troubleshooting

**The theme is not applied.** Check the `theme` value in the Browser Source URL. It must match the file name without `.json`, in lower case. An unknown name or a bad value falls back to `default`. A theme file with broken JSON or a bad value is logged as a warning.

**The theme is not in the Home list.** Check the file name is lower case and ends in `.json`. Click **Refresh**.

**The font does not load.** Check that the folder is the family slug and every file name is lower case. Check that each `url(...)` in `font.css` matches a file name exactly. Restart the app to see the name warnings in the log.

**Emoji show as boxes.** Refresh the Browser Source cache, so OBS loads the built-in emoji font. See [Emoji](#emoji).

**The old look sticks.** In OBS, open the Browser Source and click **Refresh cache of current page**.
