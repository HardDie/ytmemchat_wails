# 33. OBS chat page themes

* **Status:** Accepted
* **Date:** 2026-11-29
* **Authors:** @HardDie

---

## Context

1. The chat page has one look.
2. Only `fontSize` and `textColor` change it.
3. Streamers want the chat to match a stream theme.
4. A stream theme tool already writes a `chat-theme.json`.
5. That file mixes canvas sizes, prose, and Google Fonts links.
6. OBS may run offline, so fonts must be served locally.
7. Users want new themes without a rebuild.

## Considered options

1. **Read the stream tool's `chat-theme.json` as is**
   1. Lost. Prose values and per-canvas sizes do not map to CSS.
2. **App-owned JSON, one file per theme per canvas size**
   1. Won. Flat keys map to CSS variables; no `canvas` query.
3. **Client-side theme load in `chat.html`**
   1. Lost. The old style flashes before the theme arrives.
4. **Server-side `<link>` injection by `?theme=`**
   1. Won. The first paint already has the theme.

## Decision

Use options 2 and 4.

1. Format
   1. One theme is `<name>.json`; the name is the file name.
   2. One file targets one canvas size.
   3. The app owns the format; key names borrow from `chat-theme.json`.
   4. Unknown keys are ignored.
   5. Missing or empty keys use the `default` theme value.
   6. Values are checked before they reach CSS.
2. Fonts
   1. One family is one folder: `fonts/<family-slug>/`.
   2. The folder holds `font.css` plus font files.
   3. Themes name a family; the app finds the folder by slug.
   4. A missing family gets no import; CSS falls back to `sans-serif`.
   5. Built-in: Manrope, one variable `woff2` per subset, weights 500–700.
   6. Each family list ends with `-apple-system`, `sans-serif`, then color emoji fonts.
   7. Emoji fonts: `Apple Color Emoji`, `Segoe UI Emoji`, `Noto Color Emoji`.
   8. Theme fonts have no emoji; Chrome falls through to the emoji font.
   9. `Noto Color Emoji` is built in (OFL 1.1, about 2 MB).
   10. Every theme CSS imports it last, user themes too.
   11. System emoji fonts come first; the built-in one covers gaps.
3. Sources
   1. Built-in themes and fonts are embedded in the app.
   2. The user config folder holds more.
   3. The user folder wins on the same name.
   4. User themes: `os.UserConfigDir()/ytmemchat/themes/<name>.json`.
   5. User fonts: `os.UserConfigDir()/ytmemchat/fonts/<family-slug>/`.
   6. The user source is `os.DirFS` of the folder that holds `config.json`.
   7. The store reads only `themes/` and `fonts/` there.
   8. Files are read per request; edits show on the next OBS refresh.
   9. The app creates empty `themes/` and `fonts/` when OBS HTTP starts.
   10. A missing or unreadable user folder falls back to built-in only.
   11. `theme.CheckNames` lists user names the store would skip.
   12. Each one is a Warn log on OBS HTTP start, with the lower-case rename.
4. Serving
   1. `/obs/chat?theme=<name>` injects one theme `<link>` server side.
   2. The theme CSS has font `@import`s, then `:root` variables.
   3. An invalid or unknown name links `default`.
5. Queries
   1. `textColor` is removed; the theme sets text color.
   2. `fontSize`, `transparent`, and `cap` stay.
6. Code
   1. `internal/theme` loads themes and fonts from `fs.FS` sources.
   2. It renders CSS and has no HTTP or Wails code.
   3. `internal/obs` serves it.
   4. `theme.Builtin()` embeds `internal/theme/builtin/` (`themes/` and `fonts/`).
   5. `chat.html` `:root` holds the `default` values as `--chat-…` variables.
7. Page behavior
   1. The script reads theme variables with `getComputedStyle` per new row.
   2. Name color: stable hash of `authorName` picks from `colors.usernames`.
   3. Owner and moderator name colors win over the hash.
   4. `default` has one name color, so its look does not change.
   5. Avatar border stays the first list color.
   6. `effects.enter` names a keyframe in `chat.html`: `slideDown`, `slideUp`, `fadeIn`.
   7. `effects.expire_seconds` above 0: fade out over 400ms, then remove the row.
8. Window
   1. Configuration lists themes in a select, `default` first ([037](037-chat-theme-in-configuration.md)).
   2. A user theme shows a `user` marker.
   3. A user copy of a built-in name shows `user override`.
   4. Saving one rewrites the Chat URL shown and copied on Home.
   5. Go builds that URL.
   6. `default` or an unknown name drops the `theme` query.
   7. The choice is saved in `config.json` as `chat.theme`.
   8. **Refresh** re-reads the list from disk.
   9. **Open themes folder** creates `themes/` if needed.
   10. It then opens that folder in the OS file manager.
   11. **Save changes** saves the pick with the other settings ([037](037-chat-theme-in-configuration.md)).
   12. Empty, or the effective name unchanged, keeps the stored name.
   13. Empty or missing `chat.theme` means `default`.
   14. The Configuration form owns the theme ([037](037-chat-theme-in-configuration.md)).
   15. On load, Go resolves the saved name against the current list (`GetChatTheme`).
   16. A saved theme with no file shows as `default`; the Chat URL has no `theme` query.
   17. The saved name is not rewritten, so a file put back later is used again.
   18. Invalid or unknown names are rejected on save.
   19. A saved change also moves open chat pages that follow it ([036](036-chat-theme-autoupdate.md)).
9. Page background
   1. The theme `page` key owns the page fill.
   2. `page.background` is the opaque color; `default` keeps `#18181b`.
   3. `page.transparent` true drops the fill.
   4. CSS gets `--chat-page-background` and `--chat-page-fill`.
   5. `?transparent=1` or `true` forces transparent over the theme.
   6. `?transparent=0` or `false` forces `page.background`.
   7. Built-in `try-to-play-dark` themes are transparent.

## Consequences

### Positive

1. One theme file per canvas keeps each file small and flat.
2. Themes share font folders.
3. New themes work without a rebuild.
4. No flash of the old style in OBS.

### Negative and risks

1. Two canvas sizes mean two near-equal files.
2. URLs with `textColor` lose that color after upgrade.
3. Theme values are user input; a missed check could inject CSS.

### Neutral

1. OBS reads the theme from the Browser Source URL, unless the page follows the saved theme ([036](036-chat-theme-autoupdate.md)).
2. Stream tool themes are copied by hand; there is no importer.
