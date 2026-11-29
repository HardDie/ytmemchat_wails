# Roadmap: chat themes

* **Status:** Approved
* **Date:** 2026-11-29
* **Authors:** @HardDie

---

## 1. Goal

1. The OBS chat page can match a stream theme.
2. The Browser Source picks a theme by query: `/obs/chat?theme=<name>`.
3. No `theme` query keeps today's look.
4. Some themes and fonts are embedded in the app.
5. More themes and fonts can be added to the config folder, no rebuild.
6. The window lists themes; picking one only changes the copied Chat URL.

## 2. Working rules for every step

1. Each step runs in a clean agent.
2. Work happens on branch `feature/chat-themes`.
3. Each step ends with `make test`, `make vet`, `make fmt` green.
4. Each step updates the docs it touches in the same change.
5. Each step ends with one git commit.
6. Commit messages have no `Co-Authored-By` line and never name Claude.
7. Agents do not push.
8. The owner reviews the commit before the next step starts.

## 3. Theme file format

1. One theme is one JSON file: `<name>.json`.
2. The theme name is the file name without `.json`.
3. One file targets one canvas size.
   1. Example: `try-to-play-dark-1080.json`, `try-to-play-dark-1440.json`.
   2. There is no `canvas` query.
4. Format is owned by this app.
   1. It borrows key names from the stream theme tool's `chat-theme.json`.
   2. `sizes` is one flat object, not keyed by canvas.
   3. No import tool; theme files are written by hand.
5. Keys
   1. `fonts.username`, `fonts.message`, `fonts.badge`: `family`, `weight`.
   2. `fonts.badge` also: `letter_spacing`, `transform`.
   3. `sizes`: `message`, `username`, `badge`, `line_height`, `message_gap`.
   4. `sizes` also: `badge_padding`, `badge_radius`.
   5. `colors.message`.
   6. `colors.usernames`: a list, picked by hash of the name.
   7. `colors.roles.owner`, `colors.roles.moderator`: `name`, `badge_bg`, `badge_text`.
   8. `row`: background, padding, radius; `avatar`: on or off.
   9. `effects.text_shadow`, `effects.enter`, `effects.expire_seconds`.
6. Unknown keys are ignored, not an error.
7. Missing keys use the `default` theme value.
8. Values are checked before they reach CSS.
   1. Reject `;`, `{`, `}`, `<`, `url(`.

## 4. Font format

1. Fonts live apart from themes, so themes can share them.
2. One family is one folder: `fonts/<family-slug>/`.
   1. Slug: lower case, spaces to `-`.
   2. Example: `Manrope` → `fonts/manrope/`.
3. The folder holds `font.css` plus font files.
   1. `font.css` has `@font-face` rules with relative `url(...)`.
   2. Allowed files: `.woff2`, `.woff`, `.ttf`, `.otf`.
4. A theme names a family; the app finds the folder by slug.
5. Missing family: no import, CSS falls back to `sans-serif`.
6. Fonts are always served locally; no Google Fonts links.
7. Font file names must be lower case: `[a-z0-9._-]`.
   1. `Manrope-500-latin.woff2` is never served.
   2. Rename it to `manrope-500-latin.woff2` and fix `font.css`.
8. Emoji glyphs fall back to the system color emoji font.

## 5. Where themes and fonts live

1. Built-in, embedded with `//go:embed`.
   1. `internal/theme/builtin/themes/<name>.json`.
   2. `internal/theme/builtin/fonts/<family-slug>/`.
2. User folder, read at request time.
   1. `os.UserConfigDir()/ytmemchat/themes/<name>.json`.
   2. `os.UserConfigDir()/ytmemchat/fonts/<family-slug>/`.
3. Lookup order: user folder first, then built-in.
   1. Same name in the user folder wins.
4. A missing user folder is not an error.
5. A refresh in OBS picks up edited user files.

## 6. HTTP

1. `GET /obs/themes/{name}/theme.css`: CSS generated from the JSON.
   1. Starts with `@import` of each used font's `font.css`.
   2. Then `:root { --chat-… }` variables.
2. `GET /obs/fonts/{family}/{file}`: `font.css` and font files.
3. Names and file names match `^[a-z0-9][a-z0-9._-]{0,63}$`.
   1. No `..`; blocks path traversal.
4. Unknown theme, family, or file: 404.
5. `serveChatHTML` reads `?theme=`.
   1. It swaps a `__THEME_CSS__` token for one `<link>` with `v`.
   2. Server side, so there is no flash of the old style.
   3. Invalid or unknown name: links `default`, logs at debug.
6. `guard` wraps the new routes like every other route.
7. The stale `v` redirect already keeps every query, so `theme` survives it.

## 7. Chat page queries

1. Kept: `transparent`, `fontSize`, `cap`.
2. New: `theme`.
3. Removed: `textColor`; the theme sets text color now.
4. `fontSize` beats the theme's message and username size.

## 8. Out of scope

1. Payload stays as is: `isOwner`, `isModerator` only.
2. No member role, no Super Chat or highlight rows.
3. No theme import tool for the stream theme generator.
4. No overlay page (`/obs/overlay`) theming.
5. No theme editor in the window.
6. Theme choice no longer out of scope; see step 10.

## 9. Steps

### Step 1. ADR and `internal/theme` package

1. Goal
   1. Load themes and fonts from a list of sources; render CSS.
2. Work
   1. ADR `docs/architecture/033-obs-chat-themes.md`, Accepted.
   2. Append a row to `docs/architecture/INDEX.md`.
   3. New package `internal/theme`, no HTTP, no Wails.
   4. `Theme` struct for the format in section 3.
   5. `Store` built from an ordered list of `fs.FS` sources.
   6. `Store.Theme(name)`, `Store.Names()`, `Store.FontFile(family, file)`.
   7. `(*Theme).CSS(fontURL func(family string) string) []byte`.
   8. `ValidName(name string) bool`.
   9. `Slug(family string) string`.
3. Tests
   1. Load a fixture theme from `fstest.MapFS`.
   2. User source wins over built-in for the same name.
   3. `Names()` merges both sources, sorted, no duplicates.
   4. Bad name, missing file, broken JSON, injected CSS value.
   5. Missing keys fall back to defaults.
4. Docs
   1. Package comment and comments on every export.
   2. `go doc` row in `docs/wiki/Contributing.md`.
5. Check
   1. `make test`, `make vet`, `make fmt`.
   2. `make doc-all PKG=./internal/theme`.

### Step 2. `chat.html` on CSS variables, `default` theme, drop `textColor`

1. Goal
   1. Same look as today, but every style value is a variable.
2. Work
   1. Move colors, sizes, radii, fonts in `chat.html` to `var(--chat-…)`.
   2. `:root` defaults equal today's values exactly.
   3. Built-in `internal/theme/builtin/themes/default.json` with the same values.
   4. Embed `builtin/`.
   5. Remove the `textColor` query code.
   6. `fontSize`, `transparent`, `cap` keep working.
3. Docs
   1. `docs/wiki/Chat-URL.md`: drop the `textColor` row and examples.
   2. `CURSOR.md` chat query list.
4. Check
   1. Unit tests pass.
   2. Screenshot `/obs/chat` with a webhook line, before and after.
   3. Owner compares; they must match.

### Step 3. Serve themes and fonts over HTTP

1. Goal
   1. `/obs/chat?theme=<name>` loads that theme.
2. Work
   1. Constants in `internal/obs/contract.go`: `PathThemes`, `PathFonts`, `QueryTheme`.
   2. `obs.Config` gets a `*theme.Store`.
   3. Routes and rules from section 6.
   4. CSS gets `text/css`; fonts get their font MIME type.
   5. `http.go` builds the store from built-in only, for now.
3. Tests
   1. `theme=default` page contains its link.
   2. `theme=../x`, `theme=Nope` fall back to `default`.
   3. Font route rejects `..` and disallowed extensions.
   4. Stale `v` redirect keeps `theme`.
4. Docs
   1. `CURSOR.md`: routes table and chat query list.
   2. ADR 002 route list, if it lists every route.

### Step 4. Theme features on the chat page

1. Goal
   1. The page uses every key from section 3.
2. Work
   1. Username color by hash from `--chat-username-colors`.
   2. The hash is stable: one viewer keeps one color.
   3. Owner and moderator name and badge colors.
   4. Badge font, letter spacing, transform, padding, radius.
   5. Text shadow, line height, message gap.
   6. Row background on or off; avatar on or off.
   7. Enter animation from the theme.
   8. Optional expire: fade out after N seconds, then remove.
   9. `default` keeps today's look; hash colors are off there.
3. Check
   1. Unit tests pass.
   2. Webhook lines as owner, moderator, plain viewer.

### Step 5. Built-in `try-to-play-dark` themes and Manrope

1. Goal
   1. Ship the first real themes.
2. Work
   1. `builtin/themes/try-to-play-dark-1080.json`.
   2. `builtin/themes/try-to-play-dark-1440.json`.
   3. Values copied by hand from the stream theme tool's `chat-theme.json`.
   4. `builtin/fonts/manrope/`: 500 and 700, latin and cyrillic subsets.
   5. `font.css` for those files only.
3. Check
   1. `/obs/chat?theme=try-to-play-dark-1440&transparent=1` in OBS.
   2. Cyrillic text renders in Manrope.

### Step 6. User folder for themes and fonts

1. Goal
   1. New themes and fonts work without a rebuild.
2. Work
   1. `internal/config`: `ThemesDir()` and `FontsDir()` under the app config dir.
   2. `http.go`: store sources are `os.DirFS(user)`, then built-in.
   3. Files are read per request.
   4. Log a warning for a user font file the name rule rejects.
   5. The warning names the file and says to rename it in lower case.
3. Tests
   1. Temp dir with a user theme and a user font.
   2. User theme overrides a built-in name.
   3. An upper-case font file name logs the warning.
4. Check
   1. Put a theme JSON and a font folder in the config dir.
   2. Refresh OBS; it shows with no app restart.

### Step 7. Window: theme list and Chat URL

1. Goal
   1. The operator picks a theme; the copied Chat URL changes.
2. Work
   1. Binding returns theme names, built-in and user.
   2. Each name is marked built-in or user.
   3. Home pane: theme select next to the Chat URL.
   4. Picking one only rewrites the shown and copied URL.
   5. Step 10 saves the choice in settings.
   6. Button to open the user config folder.
   7. `make generate` after binding changes.
3. Check
   1. Binding test.
   2. `make screenshots` refreshes `docs/screenshots/window.gif`.

### Step 8. Docs sweep

1. Work
   1. New use case `docs/use-cases/obs/uc-24-chat-theme.md`, plus INDEX row.
   2. UC-05: add `theme` to the alternative scenarios.
   3. `docs/wiki/Chat-URL.md`: `theme` row and an example.
   4. New wiki page `docs/wiki/Chat-themes.md`: file format, fonts, folders.
   5. Link it from `_Sidebar.md`.
   6. README: one short line about themes.
   7. `CURSOR.md` final pass.
   8. Set this roadmap's status to Done.
   9. `Chat-themes.md` states the lower-case font file rule with a rename example.
   10. Fix the variable name in step 4: it is `--chat-colors-usernames`.

### Step 9. Emoji

Runs before step 6.

1. Goal
   1. Emoji in chat render in every theme.
2. Work
   1. Theme font stacks end with color emoji fonts.
   2. `Apple Color Emoji`, `Segoe UI Emoji`, `Noto Color Emoji`.
   3. `default` keeps today's look for text without emoji.
   4. Check `nokey`: a Unicode emoji run must keep the emoji character.
   5. Today it writes the first shortcut, such as `:grinning_face:`.
   6. Custom channel emoji stay as `:name:` text; payload is unchanged.
   7. Check the Data API client keeps Unicode emoji as is.
3. Check
   1. Unit tests for emoji runs.
   2. Browser check: emoji lines in `default` and `try-to-play-dark-1440`.

### Step 10. Save the chosen theme

Runs before step 8.

1. Goal
   1. The Home theme choice survives an app restart.
2. Work
   1. Settings get a chat theme name, saved in `config.json`.
   2. Empty or missing means `default`.
   3. Picking a theme in Home saves it at once.
   4. The Configuration pane save must not overwrite it with a stale value.
   5. On load, a saved theme that no longer exists shows as `default`.
   6. The Chat URL then has no `theme` query.
   7. The saved name is kept until the operator picks again.
   8. So a theme file put back later is picked up again.
3. Tests
   1. Save, reload, the name is kept.
   2. Saved name missing from the list gives `default` and the plain URL.
   3. Configuration save keeps the theme name.
4. Docs
   1. ADR 033: edit the window items that say nothing is saved.
   2. UC-04 if it lists saved settings.
