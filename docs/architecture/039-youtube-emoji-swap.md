# 39. Chat page swaps YouTube emoji for standard ones

* **Status:** Accepted
* **Date:** 2026-12-30
* **Authors:** @HardDie

---

## Context

1. YouTube has 100 emoji of its own, such as `:face-blue-smiling:`.
2. They are pictures, so no font has them.
3. The Data API sends only the `:name:` text.
4. The `nokey` client gets image links, but keeps only the name.
5. Chat rows showed the raw name.

## Considered options

1. **Swap each name for the closest standard emoji**
   1. Won. Works with and without an API key, and offline.
2. **Ship YouTube's pictures**
   1. Lost. No open licence is known for them.
3. **Use image links from the chat message**
   1. Lost. Links come only without an API key.

## Decision

Use option 1.

1. The table is `YOUTUBE_EMOJI` in `internal/obs/chat.html`.
2. Names come from the YouTube emoji picker; matches are picked by eye.
3. The swap runs when the page draws message text.
4. WS `messageText` is unchanged.
5. TTS and alert matching still see the `:name:` text.
6. `:socialdist:` has no good match and stays as text.
7. Channel emoji stay as text.

## Consequences

### Positive

1. Rows show an emoji in every theme.
2. No new WS field and no image requests.

### Negative and risks

1. YouTube's colors and style are lost.
2. Some matches are weak, such as 🎮 for `:text-green-game-over:`.
3. New YouTube emoji stay as text until added to the table.

### Neutral

1. Glyphs come from the emoji fonts in [033](033-obs-chat-themes.md).
