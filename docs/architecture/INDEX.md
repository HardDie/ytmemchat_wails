# Architecture decision records

ADRs live in this folder. Number them in order (`001`, `002`, …). Status is one of: Proposed, Accepted, Deprecated, Superseded.

| ID | Title | Status |
|---|---|---|
| [001](001-wails-config-obs-http.md) | Wails is the config window; OBS uses HTTP + WebSocket | Accepted |
| [002](002-obs-nested-http-paths.md) | Nested `/obs` and `/api` routes | Accepted |
| [003](003-json-user-config-dir.md) | Settings JSON under `os.UserConfigDir` | Accepted |
| [004](004-youtube-client-by-api-key.md) | Choose YouTube client by API key; never fall back on invalid key | Accepted |
| [005](005-wails-svelte-ts-layout.md) | Official `svelte-ts` layout; `package main` at repo root | Accepted |
| [006](006-internal-packages-by-surface.md) | Collapse console packages into `youtube`, `youtube/nokey`, `obs` | Accepted |
| [007](007-docs-layout.md) | README, CURSOR.md, `docs/` (ADRs, use cases, wiki) | Accepted |
| [008](008-github-actions-test-and-release.md) | GitHub Actions: tests on push, binaries on tag | Accepted |
| [009](009-obs-http-process-lifetime.md) | OBS HTTP lives with the Wails process | Accepted |
| [010](010-global-interrupt-hotkey.md) | OS-level interrupt hotkey | Accepted |
| [011](011-local-youtube-quota-estimate.md) | Local YouTube Data API quota estimate | Accepted |
| [012](012-os-keychain-api-key.md) | OS keychain for the YouTube API key | Accepted |
| [013](013-github-self-update.md) | GitHub Releases for in-app update | Accepted |
| [014](014-obs-html-one-websocket.md) | OBS pages open one WebSocket | Accepted |
| [015](015-obs-html-reconnect-timer.md) | OBS pages keep one reconnect timer | Accepted |
| [016](016-obs-html-app-closed-teardown.md) | Overlay drops media on `app_closed` and socket close; chat keeps lines | Accepted |
| [017](017-obs-html-recover-no-reload.md) | OBS pages recover in-place; scripts grouped by role | Accepted |
| [018](018-obs-html-min-sticker-time.md) | Overlay video stays at least 5s (memealerts) | Accepted |
| [019](019-obs-html-tts-queue.md) | Overlay TTS plays one at a time from a queue | Accepted |
| [020](020-obs-html-alert-overlap.md) | Overlay alerts may overlap; interrupt is TTS only | Accepted |
| [021](021-obs-html-resize-placement.md) | Overlay alert placement follows Browser Source resize | Accepted |
| [022](022-obs-html-chat-cap.md) | Chat overlay caps DOM rows; query can disable | Accepted |
| [023](023-obs-html-chat-avatar-fallback.md) | Chat avatar URL failure uses the letter canvas | Accepted |
| [024](024-obs-html-audio-sticker.md) | Overlay TTS and command audio use a fading HTML sticker | Accepted |
| [025](025-obs-html-shared-script.md) | Chat and overlay share one socket script | Accepted |
| [026](026-obs-html-version-query.md) | OBS pages and sockets carry the app version | Accepted |
| [027](027-default-commands-yaml-in-media-folder.md) | Default commands.yaml lives in the media folder | Accepted |
| [028](028-commands-pane-unique-names.md) | Commands pane blocks duplicate names before save | Accepted |
| [029](029-export-commands-zip.md) | Export commands as a zip | Accepted |
| [030](030-github-self-update-pkg.md) | GitHub self-update is a shared package | Accepted |
| [031](031-build-version-pkg.md) | Build version is a shared package | Accepted |
| [032](032-obs-http-loopback-and-guard.md) | OBS HTTP listens on loopback; LAN is opt-in; requests are guarded | Accepted |
| [033](033-obs-chat-themes.md) | OBS chat page themes | Accepted |
| [034](034-svelte-5-runes.md) | Svelte 5 with runes in the window UI | Accepted |
| [035](035-command-aliases.md) | Command aliases | Accepted |
| [036](036-chat-theme-autoupdate.md) | Chat pages follow the saved theme | Accepted |
| [037](037-chat-theme-in-configuration.md) | Chat theme is a Configuration setting | Accepted |
| [038](038-loudnorm-script.md) | Loudness normalization script for alert clips | Accepted |
| [039](039-youtube-emoji-swap.md) | Chat page swaps YouTube emoji for standard ones | Accepted |
