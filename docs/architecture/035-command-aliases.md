# 35. Command aliases

* **Status:** Accepted
* **Date:** 2026-11-29
* **Authors:** @HardDie

---

## Context

1. Viewers type the same meme under different words.
2. Before this change each word needed its own row.
   1. Every row repeated the same file, volume, and scale.
   2. A change to the clip had to be made on every copy.
3. The Commands pane should stay readable.

## Considered options

1. **Optional `aliases` list on a command**
   1. Won.
   2. One row per clip; extra words sit next to the name.
2. **Duplicate rows that share one file**
   1. Lost.
   2. No code change, but edits drift between copies.
3. **Separate alias table in the pane**
   1. Lost.
   2. A second list to scan; harder to read.

## Decision

Use option 1.

1. YAML gets `aliases: [word, …]` under a command.
   1. The key is omitted when the list is empty.
   2. Old files without it load unchanged.
2. A name or any alias triggers the same clip.
3. Names and aliases share one key space.
   1. Case-insensitive, like [028](028-commands-pane-unique-names.md).
   2. An alias may not repeat its own name.
   3. `SaveFile` and `alerts.New` both reject a clash.
4. An alias must be one word.
   1. `findToken` stops at the first space.
5. The pane shows one **Aliases** text field per row.
   1. Words are split by commas or spaces.
   2. Blank words are dropped before save.
   3. A clash turns the field red and blocks **Save YAML**.
6. Search matches aliases too.
7. **Copy commands** copies names only.

## Consequences

### Positive

1. One row per clip, so edits happen in one place.
2. The row gains one field, not a nested list.

### Negative and risks

1. An older app build ignores `aliases`.
   1. It still loads the file; aliases just do not match.

### Neutral

1. Export and import carry aliases inside `commands.yaml`.
2. Play and Play random are unchanged.
