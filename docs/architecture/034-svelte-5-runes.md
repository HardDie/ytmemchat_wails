# 34. Svelte 5 with runes in the window UI

* **Status:** Accepted
* **Date:** 2026-11-29
* **Authors:** @HardDie

---

## Context

1. The `svelte-ts` template pinned Svelte 3 and Vite 3.
2. Both were several majors behind.
3. Svelte 3 types hid a bug.
   1. `App.svelte` had an async `onMount`.
   2. Its cleanup was never called, so a timer leaked.
4. Wails does not limit the frontend stack.
   1. It runs `npm run build` and embeds `frontend/dist`.

## Considered options

1. **Svelte 5 with runes**
   1. Won. Current API, stricter types, smaller bundle.
2. **Svelte 5 in legacy mode**
   1. Lost. `export let` and `on:` are deprecated.
   2. It would leave a second migration for later.
3. **Stay on Svelte 3**
   1. Lost. No fixes, old Vite, old TypeScript.

## Decision

Use option 1.

1. Svelte 5, Vite 8, `@sveltejs/vite-plugin-svelte` 7.
2. TypeScript 6.
   1. `svelte-check` 4 does not support TypeScript 7 yet.
3. `vitePreprocess` replaces `svelte-preprocess`.
4. Components use runes.
   1. Props via `$props()`; two-way props via `$bindable()`.
   2. State via `$state`, computed values via `$derived`.
   3. Side effects via `$effect`.
5. Events are callback props (`onclick`, `onSend`).
   1. No `createEventDispatcher` and no `on:` directives.
6. Do not import `svelte/legacy`.
7. `main.ts` uses `mount()`.
8. `onMount` stays synchronous when it returns a cleanup.
   1. Async work goes in a helper it calls.

## Consequences

### Positive

1. The status timer and Wails event listeners are released on unmount.
2. `svelte-check` reports no warnings.
3. The app bundle is smaller.

### Negative and risks

1. Vite 8 needs Node 20.19+ or 22.12+.
2. Upgrading to TypeScript 7 waits on `svelte-check`.

### Neutral

1. The window looks the same.
2. Pane screenshots did not change.
