# Configuration

Every setting on the **Configuration** pane is stored on this machine. Chat and overlay URLs stay on **Home**. Click **Save changes** to persist. **Start** on Home also saves the form first.

Alerts and TTS stay off until you turn them on. Chat still works with both off. See [Getting Started](Getting-Started).

![Configuration pane](https://raw.githubusercontent.com/HardDie/ytmemchat_wails/main/docs/screenshots/config.png)

## Alerts run before TTS

Each new chat line is handled in this order:

1. The line is always sent to the **chat** page (`/obs/chat`).
2. If **Alerts** is on and the text matches a command, the **overlay** plays that media. TTS is skipped for that line.
3. If there was no alert match and **Text to speech** is on, the overlay speaks the line.

A viewer who types `@jump` sees the message in chat and gets the jump clip. The message is **not** read aloud. A line with no matching command can be spoken. Step-by-step: [Setting up commands](Setting-up-commands) and [Text to speech](Text-to-speech).

Alerts and TTS both play on the overlay page, not in the ytmemchat window. Add an OBS **Browser Source** for:

```text
http://127.0.0.1:8080/obs/overlay
```

Sound-only TTS and command audio draw nothing. Chat Browser Source query parameters are on [Chat URL](Chat-URL).

---

## Connection

### Stream / video ID

Required to **Start**. Paste the YouTube video ID, not the full URL. It is `v=` in the watch URL, or the last segment of a `/live/…` URL. The video must be live with chat enabled when you Start.

**Find latest** (same row) replaces the ID with that channel’s current live stream, or the next upcoming one if nothing is live. VODs are skipped. It needs a [YouTube API key](YouTube-API-key) and a video ID already in the field. Any recent video from the channel is enough. It does not save until you click Save or Start.

### YouTube API key

Optional. Empty uses the public live chat page. See [YouTube API key](YouTube-API-key) for what this token is, how to create one, and the default quota.

With a key, **Home** shows spent units today. That is this app’s count. `liveChatMessages.list` is 5 units. When the OS keychain works, the key is stored there. Otherwise it stays in the settings file.

### HTTP port

Local listen port for OBS pages. Default `8080`. You can enter `8080` or `:8080`. Saving a different port restarts the listener. Copy the new URLs from Home.

### Listen on the local network

Off by default. Then only this computer can open the OBS pages.

Turn it on to open the overlay on another computer. For example, you stream on one PC and play on another with headphones. On the second PC, open `http://<this PC's IP>:8080/obs/overlay` in a browser. Use the IP address, not the computer name. Saving restarts the listener.

When it is on, devices on your network can reach the pages, the media folder, and the HTTP API. Leave it off on public or shared networks.

---

## Chat theme

The look of the OBS chat page. `default` is first; your own themes show a `user` marker. Click **Save changes** to apply a new pick. Open chat sources then switch to it, and the Chat URL on Home gets `?theme=<name>`. Picking without saving changes nothing.

**Refresh** reads the themes folder again. **Open themes folder** creates it if needed and opens it. Add `autoupdate=false` to a chat source URL to keep its own theme. See [Chat themes](Chat-themes).

---

## Alerts

Off on first launch. When off, command matching is skipped, and every line can go to TTS if TTS is on.

When on, extra fields appear:

### Command token

A single character that marks a command in chat. Default `@`.

Token `@` and name `jump` match `@jump`, including `please @jump now`. The word right after the first token is the command name. Matching is case-insensitive. `@Jump` is `jump`.

If the token is present but the name is not in `commands.yaml`, that is not an alert. TTS may still speak the line.

### Media folder

Directory of those files. Browse is the only way to set it. They are served at `/obs/media/`. The overlay loads `/obs/media/<file>`. If this folder is empty, media URLs 404.

`commands.yaml` is `<media folder>/commands.yaml`. The Commands pane creates that file when you save the first command. See [Commands](Commands).

### Use custom commands.yaml path

Off by default. Turn it on to use a YAML file outside the media folder. Browse is the only way to set that path. It picks an existing `.yaml` or `.yml`.

A missing custom file fails Start. Unchecking this and saving returns to the file inside the media folder. The old custom file stays on disk.

Typical files are sound (`mp3`, `wav`), video (`webm`, `mp4`), or a GIF. Keep files inside this tree. The picker rejects paths outside it.

---

## Text to speech

Off on first launch. When on, lines that did not match an alert are synthesized and played on the overlay.

### Voice

The operating-system voice. The list comes from this machine. Leave empty for the OS default.

| OS | Engine |
|---|---|
| macOS | built-in `say` |
| Windows | PowerShell `System.Speech` |
| Linux | `espeak` (install it if the list is empty) |

Emoji is stripped before speech. A line that is only emoji is not spoken. Speech plays in OBS, not on the ytmemchat host speakers.

If Alerts is off, every chat line can be spoken, including `@jump` as ordinary text. Turn alerts on first if commands should play media instead of being read.

---

## Interrupt shortcut

Stops **only the TTS line that is playing**. Queued speech still plays. It does not stop a meme alert that is already playing.

On by default. The combination is `Ctrl+Shift+I`. That is Control, not Command, so it does not steal macOS app shortcuts.

### Key combination

1. Click **Set**, then press a shortcut that includes at least one of Ctrl, Cmd, Alt, or Shift.
2. Save to apply.

Escape cancels recording. **Default** restores `Ctrl+Shift+I`.

The shortcut is global. It works while OBS is fullscreen and while this window is in the background. Linux needs X11, not a pure Wayland session. If registration fails, Configuration and Home show the error.

Home also has **Interrupt speech** for the same action. `POST /api/interrupt` does too when the HTTP API is on.

---

## HTTP API

Off on first launch. When on, scripts on this computer can call the local server. OBS does not use these endpoints. Web pages in a browser cannot call them: requests from another site are refused.

```bash
curl -X POST http://127.0.0.1:8080/api/webhook \
     -H 'Content-Type: application/json' \
     -d '{"message": "@jump"}'

curl -X POST http://127.0.0.1:8080/api/interrupt
```

`/api/webhook` injects a fake chat line through the same alerts-then-TTS path. The author is `webhook`. YouTube Start is not required.

The **Test** pane Send button is the same path. The author is `test`. Send does **not** need this toggle.

---

## Debug

Off on first launch.

When it is on, the app log records each chat line, command match, and speech step.

OBS events include `"debug": true`. The chat and overlay browser consoles print those steps.

---

## Settings file

The pane footer shows the JSON path.

Typical locations:

| OS | Path |
|---|---|
| macOS | `~/Library/Application Support/ytmemchat/config.json` |
| Windows | `%AppData%\ytmemchat\config.json` |
| Linux | `~/.config/ytmemchat/config.json` |

The file mode is `0600`. Only your user can read it. The API key is in this file when the OS keychain is not used.

The same folder holds `themes/` and `fonts/` for your own chat themes. The app creates them on start. See [Chat themes](Chat-themes).
