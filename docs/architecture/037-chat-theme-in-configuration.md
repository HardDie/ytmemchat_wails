# 37. Chat theme is a Configuration setting

* **Status:** Accepted
* **Date:** 2026-12-04
* **Authors:** @HardDie

---

## Context

1. Home had a theme select next to the Chat URL ([033](033-obs-chat-themes.md)).
2. A pick saved at once via `SetChatTheme`.
3. Since [036](036-chat-theme-autoupdate.md), a saved pick also moves open OBS chat pages.
4. So browsing the list switched the live stream on every click.
5. Every other setting waits for **Save changes**.

## Considered options

1. **Keep the Home select; add a confirm button there**
   1. Lost. Two save buttons in two panes.
2. **Move the select into the Configuration form**
   1. Won. One Save for every setting; nothing goes live by accident.

## Decision

Use option 2.

1. Configuration pane
   1. A **Chat theme** card holds the select, **Refresh**, and **Open themes folder**.
   2. `SettingsForm.chatTheme` carries the pick.
   3. **Save changes** saves it with the other settings.
   4. **Start** on Home saves the form first, so it saves the pick too.
2. Bindings
   1. `GetChatThemes` and `OpenThemesFolder` move from Home to Configuration.
   2. `SetChatTheme` is removed.
   3. Home keeps `GetChatTheme` and `ChatURLWithTheme`, read-only.
3. Save rules
   1. `GetSettings` gives the effective theme: a missing file shows `default`.
   2. Empty, or still the effective name, keeps the stored name.
   3. So a theme file put back later is used again.
   4. `PersistSettings` checks a changed name: invalid or unknown is an error.
   5. A changed name publishes `chat_theme`; an unchanged one publishes nothing.
4. Home
   1. Shows the saved theme and a **Change** button to Configuration.
   2. The Chat URL keeps `?theme=` for the saved theme.

## Consequences

### Positive

1. Browsing themes does not touch the stream.
2. The theme follows the same Save as every other setting.

### Negative and risks

1. Picking a theme now takes two clicks: select, then Save.
2. An unsaved pick is lost when the form reloads.

### Neutral

1. Pages, sockets, and `autoupdate` are unchanged from [036](036-chat-theme-autoupdate.md).
