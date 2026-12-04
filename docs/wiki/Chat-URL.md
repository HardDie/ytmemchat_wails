# Chat URL

Copy the **Chat** URL from Home into an OBS **Browser Source**. With the default port:

```text
http://127.0.0.1:8080/obs/chat
```

Do not use a trailing slash (`/obs/chat/` is a 404). Size the source to the chat area, such as a sidebar `400×800` or full canvas `1920×1080`.

The index URL (`http://127.0.0.1:8080/`) lists the chat and overlay pages. Do not use it as an OBS source.

Add query parameters after `?`, joined with `&`. Restart or refresh the Browser Source after you change the URL.

## Parameters

| Parameter | Default | Values | What it changes |
|---|---|---|---|
| `transparent` | the theme's choice (`default`: dark `#18181b`; `try-to-play-dark`: transparent) | `1` / `true`, or `0` / `false` | `1` makes the page background transparent so gameplay shows through. `0` forces the theme's page color, even on a transparent theme. In `default`, message rows still have a light frosted panel. |
| `fontSize` | the theme size (`16px` in `default`) | A CSS size **with a unit**, for example `20px` or `1.25rem` | Message text size (author name and body). Avatars stay 32px. |
| `cap` | `100` | Positive integer, or `0` / `none` / `off` / `unlimited` | How many newest chat rows to keep. `0` and the named values mean no cap. |
| `theme` | `default` | A theme name, such as `try-to-play-dark-1080` | Loads that chat theme. An unknown name uses `default`. `fontSize` still wins over the theme's size. See [Chat themes](Chat-themes). |
| `autoupdate` | on | `0` / `false` to turn off | On: the page follows the theme saved in **Configuration** and switches by itself, even if the URL has its own `theme`. Off: the page keeps the `theme` in its URL. |

Empty values and unknown names are ignored.

Pick the theme on **Configuration** under **Chat theme**, then **Save changes**. The Chat URL on **Home** then has `theme` for you; click **Copy**. The app restores your choice on the next launch. If the saved theme file is gone, the list shows `default` and the Chat URL has no `theme`; put the file back and click **Refresh** to get it again. Themes you add to the user folder show with a `user` marker. Click **Refresh** after adding a file, or **Open themes folder** to find the folder.

Open chat sources follow your saved theme. The page reloads with the new `theme` and keeps your other values; lines on screen are cleared. When OBS loads a source later, it gets the picked theme too. Add `autoupdate=false` to a source that must keep its own theme, for example when two sources use different themes.

`v` is not one of these. The app adds it (the release tag, or the commit while developing) so OBS loads the page and `script.js` for the running build. Leave it off the Browser Source URL.

A missing or old `v` is redirected to the current one. Your `cap`, `transparent`, `fontSize`, `theme`, and `autoupdate` values stay.

## Examples

Dark panel (default), larger type:

```text
http://127.0.0.1:8080/obs/chat?fontSize=22px
```

Over gameplay, larger type:

```text
http://127.0.0.1:8080/obs/chat?transparent=1&fontSize=20px
```

Built-in `try-to-play-dark` theme for a 1440p canvas, over the stream overlay (use `try-to-play-dark-1080` on a 1080p canvas):

```text
http://127.0.0.1:8080/obs/chat?theme=try-to-play-dark-1440
```

The `try-to-play-dark` themes are already transparent. Add `transparent=0` to see them on their dark page color, for example in a normal browser.

A fixed theme that ignores the saved theme:

```text
http://127.0.0.1:8080/obs/chat?theme=try-to-play-dark-1080&autoupdate=false
```

Keep every line (no cap):

```text
http://127.0.0.1:8080/obs/chat?cap=none
```

## OBS notes

Put this URL in the Browser Source **URL** field. Leave **Custom CSS** empty unless you are adding extra rules. OBS already uses a transparent body in its default CSS.

`transparent=1` drops ytmemchat’s own page fill. With an opaque theme such as `default` and no `transparent=1`, the source is an opaque rectangle even if OBS CSS is transparent.

After editing the URL, click **Refresh cache of current page** on the source if the old look sticks.

Test pane **Flush chat** sends `type: chat_flush` on the chat socket. On-screen lines are removed. Overlay alerts stay. See [Test](Test).

## Overlay URL

```text
http://127.0.0.1:8080/obs/overlay
```

The page is already transparent. Setup is on [Setting up commands](Setting-up-commands) and [Text to speech](Text-to-speech).

| Parameter | Default | Values | What it changes |
|---|---|---|---|
| `debugAudio` | off | `1` or `true` | Shows a green square while TTS or command audio plays. Off: nothing on screen for sound-only alerts. |

The same `v` query is added on this page. Do not put it in the Browser Source URL.

Then continue with [Getting Started](Getting-Started) (Start chat) or [Configuration](Configuration) (port and overlay).
