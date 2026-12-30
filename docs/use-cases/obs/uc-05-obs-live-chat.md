# UC-05: Show live chat in OBS

**Module:** `internal/obs`  
**Status:** Ported  
**Actors:** OBS Browser Source, pipeline via `PublishChat`  
**Goal:** OBS loads `/obs/chat` and new messages appear over WebSocket  
**Preconditions:** The Wails app is open (OBS HTTP starts in `OnStartup`); chat WebSocket is connected  

## Main scenario (happy path)

1. OBS (or a browser) GETs `/obs/chat`.
2. The page derives its socket URL as a child path (`…/ws`), not a hardcoded `/ws_chat`.
3. The pipeline calls `PublishChat` with a [ChatEvent] (`authorName`, `authorPicture`, `messageText`, `publishedAt`).
4. Connected `/obs/chat/ws` clients receive that JSON.

## Alternative scenarios and errors

* **1a. Trailing slash `/obs/chat/`:** 404 (HTML routes have no trailing slash).
* **1b. `?transparent=1` (or `true`):** the page adds `body.transparent`.
* **Badges:** JSON includes `isModerator` and `isOwner`. `NewChatEvent` leaves them false.
* **GET `/`:** index lists the two OBS URLs; it is not an OBS source.
* **Process exit:** `NotifyAppClosed` then close. Pages show that ytmemchat closed and keep retrying the socket.
* **1c. `?theme=<name>`:** the page links that theme CSS server side. See [UC-24](uc-24-chat-theme.md).
* **1d. Unknown or invalid `theme`:** the page links `default`.
* **1e. `?textColor=`:** removed and ignored; the theme sets text color.
* **1f. `?transparent=0` (or `false`):** the page adds `body.opaque`; it beats a transparent theme.
* **4a. Text has a YouTube emoji name, such as `:face-blue-smiling:`:** the row shows the closest standard emoji.
* **4b. Unlisted name, such as `:socialdist:` or a channel emoji:** it stays as text.

## Postconditions

* Chat JSON field names match the console chat overlay. YouTube types are not imported here.
