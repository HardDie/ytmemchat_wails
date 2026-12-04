# Roadmap: chat page follows the saved theme

* **Status:** Done
* **Date:** 2026-12-04
* **Authors:** @HardDie

---

## 1. Goal

1. Picking a theme in Home also switches open OBS chat pages.
2. No reload or URL edit in OBS is needed.
3. A new chat query `autoupdate` controls it.
4. Following is the default.
5. `autoupdate=false` keeps the page on its own `theme` query.

## 2. Working rules for every step

1. Each step runs in a clean agent.
2. Work happens on branch `feature/chat-theme-autoupdate`.
3. Each step ends with `make test`, `make vet`, `make fmt` green.
4. Each step updates the docs it touches in the same change.
5. Each step ends with one git commit.
6. Commit messages have no `Co-Authored-By` line and never name Claude.
7. Agents do not push.
8. The owner reviews the commit before the next step starts.

## 3. The `autoupdate` query

1. Name: `autoupdate`, on `/obs/chat` only.
2. `0` or `false`: the page does not follow.
3. Missing, `1`, `true`, or any other value: the page follows.
4. Same value style as `transparent`.
5. The copied Chat URL in Home has no `autoupdate`.
   1. Following is the default, so it is not needed.

## 4. Which theme a page wants

1. The saved theme is `App.ChatTheme()`.
   1. It is the effective name: missing or unknown gives `default`.
2. The page theme is its `theme` query, resolved the same way.
   1. Missing, invalid, or unknown gives `default`.
3. A following page whose theme differs moves to the saved theme.
4. A page with `autoupdate=false` never moves.
5. A following page with an explicit `theme` query still follows.

## 5. How the page moves

1. The new URL is the same path with every query kept.
2. Only `theme` changes.
   1. Saved `default` drops `theme` from the URL.
3. `v`, `cap`, `transparent`, `fontSize`, `autoupdate` stay.
4. The page uses `location.replace`, like `version_redirect`.
5. The reload clears lines on screen; this is accepted.

## 6. Three triggers

1. Page load: `GET /obs/chat`.
   1. A following page with a different theme gets a 302.
   2. Target: the URL from section 5.
   3. Server side, so the old theme never paints.
   4. The stale `v` redirect runs first; the theme redirect runs after it.
2. Socket connect: `/obs/chat/ws`.
   1. After the upgrade the server sends one `chat_theme` event.
   2. It goes to that client only.
   3. It covers a page OBS served from cache.
3. Operator pick: `SetChatTheme` in Home.
   1. After a successful save, the app publishes `chat_theme` to every chat client.
   2. A failed save publishes nothing.

## 7. Socket payload

1. New `ChatEvent.Type` value: `chat_theme`.
2. New field `ChatEvent.Theme`, `json:"theme,omitempty"`.
   1. It holds the effective saved name.
3. Additive only; chat lines do not change.
4. The page decides; the server does not track each client's query.
   1. `autoupdate` off: ignore.
   2. Same theme as the page: ignore.
   3. Else build the section 5 URL and `location.replace` it.
5. Older pages ignore an unknown `type`.

## 8. Out of scope

1. No overlay page (`/obs/overlay`) change.
2. No in-place CSS swap without reload.
3. No push when a theme file is edited or deleted on disk.
   1. The page picks that up on its next load.
4. No per-source theme list in the app.

## 9. Steps

### Step 1. ADR and server side in `internal/obs`

1. Goal
   1. The server redirects and pushes; the page does nothing new yet.
2. Work
   1. ADR `docs/architecture/036-chat-theme-autoupdate.md`, Accepted.
   2. Append a row to `docs/architecture/INDEX.md`.
   3. `contract.go`: `QueryAutoUpdate`, `PayloadTypeChatTheme`, `ChatEvent.Theme`.
   4. `ChatThemeEvent(name string) ChatEvent` builder.
   5. `obs.Config` gets `ChatTheme func() string`.
      1. Nil means follow is off: no redirect, no connect event.
   6. `serveChatHTML`: 302 per section 6.1.
   7. Chat socket: one `chat_theme` event on connect per section 6.2.
   8. `Server.PublishChatTheme(name string)` sends to every chat client.
3. Tests
   1. Following page with another theme gets 302 to the section 5 URL.
   2. Saved `default` drops `theme`; other queries stay.
   3. `autoupdate=0` and `autoupdate=false` get no redirect.
   4. Same theme gets no redirect.
   5. Stale `v` and a different theme: the `v` redirect wins.
   6. Socket connect receives `chat_theme` with the saved name.
   7. `PublishChatTheme` reaches every chat client.
   8. Nil `ChatTheme` keeps today's behavior.
4. Docs
   1. Comments on every new export.
   2. `CURSOR.md`: chat query list and chat WS payloads.

### Step 2. Chat page handles `chat_theme`

1. Goal
   1. A following page moves when the event arrives.
2. Work
   1. `chat.html` reads `autoupdate` per section 3.
   2. `handleChatMessage` handles `chat_theme` per section 7.4.
   3. Build the URL from `location.search`; keep every other query.
   4. Log the step with `debugStep`, like `chat_flush`.
3. Check
   1. Unit tests pass.
   2. Browser: open `/obs/chat`, pick a theme in Home, the page moves.
   3. Browser: open `/obs/chat?autoupdate=false`, pick a theme, the page stays.
   4. Browser: pick `default`, the following page drops `theme`.

### Step 3. App wiring

1. Goal
   1. Home picks reach the pages.
2. Work
   1. `http.go` passes `a.ChatTheme` as `obs.Config.ChatTheme`.
   2. `SetChatTheme` calls `PublishChatTheme` after a successful save.
   3. Publish the effective name from `ChatTheme()`.
   4. Home: one short hint under the theme select.
      1. Example: "Open OBS chat pages switch too. Add `autoupdate=false` to keep one fixed."
3. Tests
   1. `SetChatTheme` success publishes the name.
   2. `SetChatTheme` failure publishes nothing.
   3. `http_theme_test.go`: page load redirect through the real wiring.
4. Check
   1. `make screenshots` if the hint changes the Home pane.

### Step 4. Docs sweep

1. Work
   1. New use case `docs/use-cases/obs/uc-25-chat-theme-autoupdate.md`, plus INDEX row.
   2. UC-24: link UC-25 from the theme pick scenario.
   3. `docs/wiki/Chat-URL.md`: `autoupdate` row and an example.
   4. `docs/wiki/Chat-URL.md`: redirect note lists `autoupdate` as kept.
   5. `docs/wiki/Chat-themes.md`: one paragraph on following the Home pick.
   6. README: one short line, if themes are mentioned there.
   7. ADR 033 window items: note that a pick now also moves pages.
   8. `CURSOR.md` final pass.
   9. Set this roadmap's status to Done.

### Step 5. Theme pick moves to Configuration

Added after steps 1–4 shipped.

1. Goal
   1. Browsing themes must not switch the stream; only Save does.
2. Work
   1. ADR `docs/architecture/037-chat-theme-in-configuration.md`, plus INDEX row.
   2. `SettingsForm.chatTheme`; **Save changes** saves it.
   3. `GetChatThemes` and `OpenThemesFolder` move to the Configuration binding.
   4. `SetChatTheme` is removed; `PersistSettings` checks and publishes a changed theme.
   5. Home shows the saved theme read-only, with **Change** to Configuration.
3. Tests
   1. Unchanged or empty form theme keeps the stored name.
   2. A changed theme publishes; an unchanged save publishes nothing.
   3. A missing theme name is rejected.
4. Docs
   1. ADR 033 and 036 window lines, UC-04, UC-24, UC-25, wiki, `CURSOR.md`.
   2. `make screenshots`.

## 10. Risks

1. Upgrade changes existing OBS sources.
   1. A source with its own `theme` now follows the Home pick.
   2. Two sources with different themes need `autoupdate=false` on one.
   3. Release notes and the wiki must say so.
2. The move reloads the page; lines on screen are lost.
3. A theme file removed after a pick makes the page fall back to `default` on its next load.
