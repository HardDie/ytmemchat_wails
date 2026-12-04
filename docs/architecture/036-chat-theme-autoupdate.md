# 36. Chat pages follow the saved theme

* **Status:** Accepted
* **Date:** 2026-12-04
* **Authors:** @HardDie

---

## Context

1. The OBS chat page reads its theme from the `theme` query ([033](033-obs-chat-themes.md)).
2. A Home pick only changes the copied Chat URL.
3. To switch, the operator must edit every Browser Source URL.
4. Some sources must keep a fixed theme.

## Considered options

1. **Server tracks each client's query and sends a ready URL**
   1. Lost. The hub stays generic; the page already knows its own URL.
2. **Broadcast the saved name; the page decides**
   1. Won. One small event; the page keeps its other queries itself.
3. **Swap the theme `<link>` in place, no reload**
   1. Lost. OBS reloads the old URL later, so the server must redirect anyway.
   2. Rows already on screen keep their old hash colors.

## Decision

Use option 2, plus a server redirect on page load.

1. Query
   1. `autoupdate` on `/obs/chat` (`obs.QueryAutoUpdate`).
   2. `0` or `false`: the page keeps its own `theme`.
   3. Missing or any other value: the page follows.
2. Saved theme
   1. `obs.Config.ChatTheme` returns the saved name.
   2. Nil means pages never follow.
   3. The server resolves it like a `theme` query: unknown gives `default`.
3. Page load
   1. A following page with another theme gets a 302.
   2. The target keeps every query; only `theme` changes.
   3. `default` drops `theme`.
   4. The stale `v` redirect ([026](026-obs-html-version-query.md)) runs first.
4. Socket
   1. A following page gets one `chat_theme` event on connect.
   2. It is written under the hub lock, before any later broadcast.
   3. `Server.PublishChatTheme` sends `chat_theme` to every chat client.
   4. `ChatEvent.Theme` holds the name; the field is additive.
5. Page
   1. `autoupdate` off, or the same theme: ignore the event.
   2. Else `location.replace` with only `theme` changed.

## Consequences

### Positive

1. One saved theme change switches every following source.
2. The old theme never paints on a fresh load.
3. A page OBS served from cache still moves on connect.

### Negative and risks

1. Following is the default, so existing sources change on upgrade.
2. Two sources with different themes need `autoupdate=false` on one.
3. The move reloads the page; rows on screen are lost.

### Neutral

1. A theme file edited or removed on disk is not pushed.
2. The overlay page is unchanged.
3. The pick is saved from Configuration since [037](037-chat-theme-in-configuration.md).
