# Setting up commands

A command is a chat trigger (for example `@jump`) that plays a clip on the OBS **overlay**. The desktop window does not show the clip. Chat text still appears on the chat page.

Alerts are off on first launch. Finish [Getting Started](Getting-Started) first if you have not pasted a stream ID yet. Field-by-field notes for the editor are on [Commands](Commands).

## What you need

- ytmemchat running. The local server starts with the app.
- A folder of media files on this machine
- [OBS Studio](https://obsproject.com/) on the **same computer**. The URLs use `127.0.0.1`.

## 1. Turn alerts on

1. Open **Configuration**.
2. Turn **Alerts** on.
3. Leave **Command token** at `@` unless you want a different single character.
4. Set **Media folder** with **Browse**. The path cannot be typed. `commands.yaml` is created there when you save the first command.
5. Leave **Use custom commands.yaml path** off unless the YAML file lives somewhere else. **Browse** is the only way to set that path. It picks an existing `.yaml` or `.yml`.
6. Click **Save changes**.

![Configuration pane with Alerts on](https://raw.githubusercontent.com/HardDie/ytmemchat_wails/main/docs/screenshots/config.png)

If the media folder is empty, matching is skipped and Start still works. A missing default `commands.yaml` also skips matching. A missing custom file, or invalid YAML, **fails Start**.

## 2. Add commands

Open **Commands**. Each row is one trigger.

![Commands pane](https://raw.githubusercontent.com/HardDie/ytmemchat_wails/main/docs/screenshots/commands.png)

| Field | Meaning |
|---|---|
| **Name** | Word after the token. `jump` matches `@jump`. Unique ignoring case. |
| **Aliases** | Optional extra words for the same clip. `hop, leap` makes `@hop` and `@leap` play it too. |
| **File** | Path inside the media folder (`jump.webm` or `clips/jump.mp4`). The folder icon is the only way to set it. |
| **Volume** | Playback gain. Blank means `1`. When set: `0` or more, at most two decimal digits. |
| **Scale** | Picture size. Same rules as volume. Blank means `1`. Audio-only files ignore scale. |

**Add command**, then **Save YAML**. Saving applies the file. You do not need YouTube **Start**. **Reload** throws away unsaved edits.

**Copy commands** copies every name with the token, one per line. Paste that text where viewers can read it.

Export and import are on [Commands](Commands).

The folder icon rejects files outside the media folder. Put clips in that folder. Subfolders are fine. If Name is empty, the filename without its extension becomes the Name.

Typical files:

| Kind | Extensions | On the overlay |
|---|---|---|
| Video | `webm`, `mp4`, `mov` | White frame, sound, random spot |
| Picture | `gif`, `png`, `jpg`, `jpeg`, `webp` | White frame, no sound, random spot |
| Sound | `mp3`, `wav`, `ogg`, `aac`, `flac` | Sound only (nothing drawn unless you debug) |

## 3. Add the overlay in OBS

Commands play on the **Overlay** URL from Home, not on the chat page.

```text
http://127.0.0.1:8080/obs/overlay
```

1. In OBS, add a **Browser Source**.
2. Paste that URL. No trailing slash (`/obs/overlay/` is a 404). Do not use `http://127.0.0.1:8080/`.
3. Set **Width** and **Height** to the area where clips may appear. Full canvas (`1920×1080`) is the usual choice. Clips sit at random in that rectangle, slightly rotated, up to about 400×400 pixels before **Scale**.
4. Leave **Custom CSS** empty.
5. Turn on **Control audio via OBS** so clip sound is in the mixer and on the stream.

The page background is already transparent. A video or picture gets a white rounded frame. A sound-only command draws nothing.

The app adds a `v` query so OBS loads the page for this build. Leave `v` off the URL you paste. Details shared with the chat page are on [Chat URL](Chat-URL#overlay-url).

Keep this source in scenes where alerts should play. **Shutdown source when not visible** (OBS default) stops the page when the source is hidden, or when you switch to a scene that does not include it.

**Refresh browser when scene becomes active** reloads the page and cuts a clip that is still playing.

Chat is a second Browser Source (`/obs/chat`). It lists messages. It does not play command media. Query parameters for that page are on [Chat URL](Chat-URL).

If the port on Configuration is not `8080`, save first, then copy the Overlay URL from Home.

## How a match works

Alerts run before speech. The full order is on [Configuration](Configuration#alerts-run-before-tts).

If **Alerts** is on, ytmemchat looks for the token. The word right after the **first** token is the command name. `please @jump now` is `jump`. Matching ignores case (`@Jump` is `jump`).

A name or alias in `commands.yaml` plays that file on the overlay. That line is not spoken. A token with an unknown name is not an alert. Speech may still read the whole line. See [Text to speech](Text-to-speech).

Several commands can be on screen at once. Their audio can overlap. **Interrupt speech** does not stop a command clip.

On-screen time:

| Kind | How long it stays |
|---|---|
| Video | At least 5 seconds, or the file length if that is longer. Fade-out starts half a second before it goes. A short clip plays its sound once, then stays until that time. |
| Picture (including GIF) | About 6 seconds, then fade. |
| Sound | At least 5 seconds, or the file length if that is longer. No picture. |

A file the overlay cannot load disappears. Check that the name in **File** exists under the media folder.

## Try it without YouTube

On **Commands**, **Play random** sends one command that has a file. Open a row menu and click **Play** to send one specific clip. Neither needs a chat line. Both need Alerts On, the overlay Browser Source open, and Home showing **Listening**.

On **Test**, type `@jump` and click **Send**. The chat page shows author `test`, and the overlay plays the clip. **Start** is not required. See [Test](Test).

## Even out clip loudness

Clips from different sources often play at very different loudness. **Volume** can only make a clip quieter. A script in the repository re-encodes clips to one loudness level instead. It is not in the window yet.

You need a [source checkout](https://github.com/HardDie/ytmemchat_wails#from-source), Go, and [ffmpeg](https://ffmpeg.org/) (`ffmpeg` and `ffprobe` on `PATH`).

First run a report. Nothing changes on disk:

```bash
go run ./scripts/loudnorm -media ~/alerts
```

It lists each clip from `commands.yaml` with its loudness (LUFS), true peak, and the gain it needs. Then re-encode:

```bash
go run ./scripts/loudnorm -media ~/alerts -apply
```

To fix only clips you just added, name them after the flags. Paths are inside the media folder, or absolute:

```bash
go run ./scripts/loudnorm -media ~/alerts -apply jump.webm clips/boom.mp3
```

File names do not change, so `commands.yaml` keeps working. Originals are copied to `.loudnorm-backup` inside the media folder before the first change. Copy one back to undo. Later runs, including `-force` and a new `-target`, always encode from that original, so quality does not drop with each run. If you replace a clip with a new file under the same name, the script notices and backs up the new file instead. Video is copied as is; only the sound is re-encoded. Pictures and clips without sound are skipped, and so are clips already close to the target.

Once the clips match, old **Volume** values that only fixed loudness are no longer needed. Add `-reset-volume` to `-apply` to clear **Volume** on every clip the script changed. This rewrites `commands.yaml`. Click **Reload** on Commands afterwards.

| Flag | Default | Meaning |
|---|---|---|
| `-target` | `-16` | Loudness in LUFS. Lower is quieter. |
| `-tp` | `-1.5` | Highest true peak in dBTP. |
| `-tolerance` | `1` | Skip clips already this close to the target (LU). |
| `-force` | off | Re-encode even clips already at the target. |
| `-commands` | `<media>/commands.yaml` | Custom commands file. |
| `-backup` | `<media>/.loudnorm-backup` | Where originals go. |

A clip with sharp peaks can end a little below the target, because the peak limit wins. Later runs show it as `peak-limited` and leave it alone, since another re-encode would not make it louder. `-force` re-encodes it anyway.

If your ffmpeg has no Vorbis encoder (Homebrew builds do not), Vorbis sound in `.webm` files is re-encoded as Opus. Browsers and OBS play both.

If every clip is too loud or too quiet next to your game and voice, change `-target` and run with `-force`. Then set the overlay Browser Source volume in OBS once.
