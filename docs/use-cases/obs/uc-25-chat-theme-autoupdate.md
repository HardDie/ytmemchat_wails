# UC-25: Chat pages follow the saved theme

**Module:** `internal/obs` (wired by `app_theme.go`)  
**Status:** Implemented  
**Actors:** Operator in the Configuration pane, OBS Browser Source  
**Goal:** Open chat sources switch to the picked theme with no URL edit  
**Preconditions:** OBS HTTP is up; a chat source is open without `autoupdate=false`  

## Main scenario (happy path)

1. The operator picks a theme in **Configuration** and clicks **Save changes**.
2. `SaveSettings` saves it in `config.json` as `chat.theme`.
3. The app sends `chat_theme` with `theme` on the chat socket.
4. Each chat page compares the name with its own `theme` query.
5. A page with another theme calls `location.replace`.
6. The new URL has the picked `theme`; every other query stays.
7. The server serves the page with the picked theme.
8. The page reconnects and gets one `chat_theme` with the same name.
9. The names match, so the page stays.

## Alternative scenarios and errors

* **1a. `default` picked:** the new URL has no `theme` query.
* **2a. Save fails or the name is unknown:** nothing is sent; pages stay.
* **4a. `autoupdate=0` or `false`:** the page ignores the event and keeps its theme.
* **4b. Same theme already shown:** the page stays.
* **5a. Rows on screen:** the reload removes them.
* **7a. OBS loads a source URL with another theme:** the server answers 302 to the picked theme.
* **7b. Same case with an old `v`:** the `v` redirect runs first, then the theme redirect.
* **7c. Saved theme file removed:** the page follows `default` on its next load.
* **8a. OBS served the page from cache:** the connect event moves it.
* **2b. Save with the theme unchanged:** nothing is sent.

## Postconditions

* Every following chat page shows the saved theme.
* Pages with `autoupdate=false` keep their own `theme`.
