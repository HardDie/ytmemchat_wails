# UC-24: Apply a chat theme

**Module:** `internal/theme` (served by `internal/obs`)  
**Status:** Implemented  
**Actors:** Operator in the Configuration pane, OBS Browser Source  
**Goal:** The OBS chat page shows the chosen theme from the first paint  
**Preconditions:** The Wails app is open; OBS HTTP is up  

## Main scenario (happy path)

1. The operator opens **Configuration**.
2. The **Chat theme** card lists themes in a select, `default` first.
3. The operator picks a theme, such as `try-to-play-dark-1440`, and clicks **Save changes**.
4. `SaveSettings` saves it in `config.json` as `chat.theme`.
5. Home shows the Chat URL as `/obs/chat?theme=<name>`.
6. The operator copies that URL into an OBS Browser Source.
7. OBS GETs `/obs/chat?theme=<name>`.
8. The server swaps the theme token for one `<link>` to `/obs/themes/<name>/theme.css`.
9. The theme CSS `@import`s each used font's `font.css`.
10. Then it sets the `--chat-…` variables in `:root`.
11. Fonts load from `/obs/fonts/<family-slug>/<file>`.
12. New chat rows use the theme colors, sizes, fonts, and effects.

## Alternative scenarios and errors

* **3a. `default` picked:** the Chat URL has no `theme` query.
* **7a. Unknown or invalid `theme`:** the page links `default`; logged at debug.
* **7b. Theme file does not parse:** the page links `default`; logged at warn.
* **7c. Direct GET of a broken `theme.css`:** 500, logged.
* **7d. Invalid or unknown theme or font route:** 404.
* **1a. Saved theme file removed:** Home shows `default`.
* **1b. Same case:** the Chat URL has no `theme` query.
* **1c. Same case:** the saved name stays; a file put back later is used again.
* **2a. User theme with a built-in name:** the user file wins; Home marks it `user override`.
* **2b. New user theme:** **Refresh** re-reads the list; it shows with a `user` marker.
* **11a. User font file name with upper case:** it is never served.
* **11b. Same case:** OBS HTTP start logs a warning with the path and the lower-case rename.
* **11c. Theme family with no font folder:** no `@import`; text falls back to `-apple-system`, `sans-serif`.
* **12a. `?fontSize=` set:** it beats the theme message and username size.
* **12b. Emoji in a line:** theme fonts have no emoji glyphs.
* **12c. Same case:** the font list ends with system color emoji fonts, so emoji render there.
* **Edit a user theme:** files are read per request; an OBS refresh shows the change.
* **12d. Theme `page.transparent` true:** the page has no fill; OBS shows the scene below.
* **12e. `?transparent=1` set:** the page is transparent whatever the theme says.
* **12f. `?transparent=0` set:** the page uses the theme `page.background` color.
* **4a. Pick while chat sources are open:** they switch too; see [UC-25](uc-25-chat-theme-autoupdate.md).
* **3a. Pick without Save:** nothing is stored; Home and OBS keep the old theme.
* **4b. Save with the theme unchanged:** the stored name stays, even when its file is gone.
* **12g. No system emoji font:** emoji render in the built-in `Noto Color Emoji`.

## Postconditions

* `chat.theme` holds the last pick; the OBS URL carries the theme.
* `transparent`, `fontSize`, and `cap` still work with any theme.
