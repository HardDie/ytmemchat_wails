<script lang="ts">
  import { onDestroy, onMount } from 'svelte'
  import { GetTTSVoices } from '../../wailsjs/go/configuration/Configuration.js'
  import type { configuration } from '../../wailsjs/go/models'

  interface Props {
    streamId: string;
    apiKey: string;
    port: string;
    listenLan: boolean;
    ttsEnabled: boolean;
    ttsVoiceName: string;
    alertsEnabled: boolean;
    alertsToken: string;
    alertsMediaPath: string;
    alertsCommandsFilePath: string;
    alertsCommandsFileCustom: boolean;
    webhookEnabled: boolean;
    interruptHotkeyEnabled: boolean;
    interruptHotkeyChord: string;
    interruptHotkeyError: string;
    apiKeyInKeychain: boolean;
    debug: boolean;
    chatTheme: string;
    chatThemes: configuration.ChatTheme[];
    onRefreshThemes: () => Promise<void>;
    onOpenThemes: () => Promise<void>;
    saving: boolean;
    configPath: string;
    onSave: () => Promise<void>;
    onLookup: () => Promise<void>;
    lookingUp: boolean;
    onPickYaml: () => Promise<void>;
    onPickMedia: () => Promise<void>;
  }

  let {
    streamId = $bindable(),
    apiKey = $bindable(),
    port = $bindable(),
    listenLan = $bindable(),
    ttsEnabled = $bindable(),
    ttsVoiceName = $bindable(),
    alertsEnabled = $bindable(),
    alertsToken = $bindable(),
    alertsMediaPath = $bindable(),
    alertsCommandsFilePath = $bindable(),
    alertsCommandsFileCustom = $bindable(),
    webhookEnabled = $bindable(),
    interruptHotkeyEnabled = $bindable(),
    interruptHotkeyChord = $bindable(),
    interruptHotkeyError,
    apiKeyInKeychain,
    debug = $bindable(),
    chatTheme = $bindable(),
    chatThemes,
    onRefreshThemes,
    onOpenThemes,
    saving,
    configPath,
    onSave,
    onLookup,
    lookingUp,
    onPickYaml,
    onPickMedia
  }: Props = $props();

  let voices: configuration.TTSVoice[] = $state([])
  let recording = $state(false)

  let selected = $derived(voices.find((v) => v.name === ttsVoiceName))
  let hasApiKey = $derived(apiKey.trim() !== '')
  let lookupDisabled = $derived(lookingUp || !hasApiKey)

  function themeLabel(t: configuration.ChatTheme): string {
    if (t.user && t.builtin) return `${t.name} · user override`
    if (t.user) return `${t.name} · user`
    return t.name
  }

  function voiceLabel(v: configuration.TTSVoice): string {
    const bits = [v.name]
    if (v.languages) {
      bits.push(v.languages)
    }
    if (v.gender) {
      bits.push(v.gender)
    }
    return bits.join(' — ')
  }

  function chordFromEvent(e: KeyboardEvent): string | null {
    if (['Control', 'Shift', 'Alt', 'Meta'].includes(e.key)) {
      return null
    }
    const key = keyName(e)
    if (!key) {
      return null
    }
    const parts: string[] = []
    if (e.ctrlKey) {
      parts.push('Ctrl')
    }
    if (e.metaKey) {
      parts.push('Cmd')
    }
    if (e.altKey) {
      parts.push('Alt')
    }
    if (e.shiftKey) {
      parts.push('Shift')
    }
    if (parts.length === 0) {
      return null
    }
    parts.push(key)
    return parts.join('+')
  }

  function keyName(e: KeyboardEvent): string {
    const c = e.code || ''
    if (c.startsWith('Key') && c.length === 4) {
      return c.slice(3)
    }
    if (c.startsWith('Digit') && c.length === 6) {
      return c.slice(5)
    }
    if (/^F([1-9]|1[012])$/.test(c)) {
      return c
    }
    const named: Record<string, string> = {
      Space: 'Space',
      Escape: 'Escape',
      Tab: 'Tab',
      Enter: 'Enter',
      Backspace: 'Delete',
      Delete: 'Delete',
      ArrowLeft: 'Left',
      ArrowRight: 'Right',
      ArrowUp: 'Up',
      ArrowDown: 'Down',
    }
    return named[c] || named[e.key] || ''
  }

  function stopRecord(): void {
    if (!recording) {
      return
    }
    recording = false
    if (typeof window !== 'undefined') {
      window.removeEventListener('keydown', onRecordKey, true)
    }
  }

  function startRecord(): void {
    if (recording) {
      return
    }
    recording = true
    window.addEventListener('keydown', onRecordKey, true)
  }

  function onRecordKey(e: KeyboardEvent): void {
    if (!recording) {
      return
    }
    e.preventDefault()
    e.stopPropagation()
    if (e.key === 'Escape' && !e.ctrlKey && !e.metaKey && !e.altKey && !e.shiftKey) {
      stopRecord()
      return
    }
    const chord = chordFromEvent(e)
    if (!chord) {
      return
    }
    interruptHotkeyChord = chord
    stopRecord()
  }

  onDestroy(stopRecord)

  onMount(async () => {
    try {
      voices = (await GetTTSVoices()) ?? []
    } catch {
      voices = []
    }
  })
</script>

<div class="pane-dock config-pane">
<div class="pane-scroll">
<p class="lead">Stored on this machine. Chat and overlay URLs are on Home.</p>

<section class="card">
  <header class="card-head">
    <h2>Connection</h2>
  </header>
  <label class="field">
    Stream / video ID
    <span class="path-row">
      <input autocomplete="off" bind:value={streamId} spellcheck="false" type="text" />
      <button
        class="btn btn-small"
        disabled={lookupDisabled}
        title={hasApiKey ? 'Find the current live or upcoming stream' : 'A YouTube API key is required'}
        type="button"
        onclick={onLookup}
      >
        {lookingUp ? 'Finding…' : 'Find latest'}
      </button>
    </span>
  </label>
  <p class="hint">
    Paste one recent video from the channel. Find latest replaces it with the live stream, or the next upcoming one, and skips finished videos. Save to keep the new ID.
    {#if !hasApiKey}
      Find latest needs a YouTube API key.
    {/if}
  </p>

  <label class="field">
    YouTube API key
    <input autocomplete="off" bind:value={apiKey} spellcheck="false" type="password" />
  </label>
  <p class="hint">Optional. Leave empty to read public chat with no quota. A bad key stays an error until you clear or fix it.
    {#if apiKeyInKeychain}
      Stored in the OS keychain.
    {:else}
      Stored in the settings file. The keychain is unavailable.
    {/if}
  </p>

  <label class="field">
    HTTP port
    <input autocomplete="off" bind:value={port} spellcheck="false" type="text" />
  </label>
  <p class="hint">Saving a new port restarts the local OBS listener.</p>
  <label class="toggle">
    Listen on the local network
    <input bind:checked={listenLan} type="checkbox" />
  </label>
  <p class="hint">
    Off: only this PC can open the OBS pages. On: another PC can open them at http://&lt;this PC's IP&gt;:{port.replace(/^:/, '')}/obs/overlay.
  </p>
</section>

<section class="card">
  <header class="card-head">
    <h2>Chat theme</h2>
  </header>
  <label class="field">
    Theme
    <span class="theme-pick">
      <select aria-label="Chat theme" bind:value={chatTheme}>
        {#each chatThemes as t}
          <option value={t.name}>{themeLabel(t)}</option>
        {/each}
      </select>
      <button class="btn btn-small" title="Read the themes folder again" type="button" onclick={onRefreshThemes}>Refresh</button>
      <button class="btn btn-small" title="Open the user themes folder" type="button" onclick={onOpenThemes}>Open themes folder</button>
    </span>
  </label>
  <p class="hint">Applied when you save. Open chat sources then switch to it. Add <code>autoupdate=false</code> to a source URL to keep its own theme.</p>
</section>

<section class="card" class:card-compact={!alertsEnabled}>
  <header class="card-head">
    <h2>Alerts</h2>
    <label class="toggle toggle-head">
      {alertsEnabled ? 'On' : 'Off'}
      <input bind:checked={alertsEnabled} type="checkbox" />
    </label>
  </header>
  {#if alertsEnabled}
    <label class="field">
      Command token
      <input autocomplete="off" bind:value={alertsToken} maxlength="1" spellcheck="false" type="text" />
    </label>
    <p class="hint">Single character, for example <code>@</code>.</p>
    <label class="field">
      Media folder
      <span class="path-row">
        <input readonly autocomplete="off" bind:value={alertsMediaPath} spellcheck="false" title="Choose a folder with Browse" type="text" />
        <button class="btn btn-small" type="button" onclick={onPickMedia}>Browse</button>
      </span>
    </label>
    <p class="hint">The overlay loads these files from <code>/obs/media/</code>. Saving the first command creates <code>commands.yaml</code> here.</p>
    <label class="toggle">
      Use custom commands.yaml path
      <input bind:checked={alertsCommandsFileCustom} type="checkbox" />
    </label>
    {#if alertsCommandsFileCustom}
      <label class="field">
        commands.yaml
        <span class="path-row">
          <input readonly autocomplete="off" bind:value={alertsCommandsFilePath} spellcheck="false" title="Choose a file with Browse" type="text" />
          <button class="btn btn-small" type="button" onclick={onPickYaml}>Browse</button>
        </span>
      </label>
      <p class="hint">After you save this path, edit the commands in the Commands pane. Start fails if the file is missing.</p>
    {/if}
  {/if}
</section>

<section class="card" class:card-compact={!ttsEnabled}>
  <header class="card-head">
    <h2>Text to speech</h2>
    <label class="toggle toggle-head">
      {ttsEnabled ? 'On' : 'Off'}
      <input bind:checked={ttsEnabled} type="checkbox" />
    </label>
  </header>
  {#if ttsEnabled}
    <label class="field">
      Voice
      {#if voices.length > 0}
        <select bind:value={ttsVoiceName}>
          <option value="">System default</option>
          {#if ttsVoiceName && !voices.some((v) => v.name === ttsVoiceName)}
            <option value={ttsVoiceName}>{ttsVoiceName}</option>
          {/if}
          {#each voices as v}
            <option value={v.name}>{voiceLabel(v)}</option>
          {/each}
        </select>
      {:else}
        <input autocomplete="off" bind:value={ttsVoiceName} placeholder="System default" spellcheck="false" type="text" />
      {/if}
    </label>
    {#if selected}
      <p class="hint voice-meta">
        {#if selected.languages}
          <span>{selected.languages}</span>
        {/if}
        {#if selected.gender}
          <span>{selected.gender}</span>
        {/if}
        {#if selected.details}
          <span class="voice-details">{selected.details}</span>
        {/if}
      </p>
    {:else}
      <p class="hint">Leave empty for the operating-system default voice.</p>
    {/if}
  {/if}
</section>

<section class="card" class:card-compact={!interruptHotkeyEnabled}>
  <header class="card-head">
    <h2>Interrupt shortcut</h2>
    <label class="toggle toggle-head">
      {interruptHotkeyEnabled ? 'On' : 'Off'}
      <input bind:checked={interruptHotkeyEnabled} type="checkbox" />
    </label>
  </header>
  {#if interruptHotkeyEnabled}
    <label class="field">
      Key combination
      <span class="path-row">
        <input
          readonly
          class:recording
          autocomplete="off"
          spellcheck="false"
          type="text"
          value={recording ? 'Press a shortcut…' : interruptHotkeyChord}
        />
        <button class="btn btn-small" type="button" onclick={startRecord}>Set</button>
        <button class="btn btn-small" type="button" onclick={() => { stopRecord(); interruptHotkeyChord = 'Ctrl+Shift+I' }}>Default</button>
      </span>
    </label>
    <p class="hint">
      Works in fullscreen OBS and in the background. Use Ctrl, Cmd, Alt, or Shift. Escape cancels. Save to apply. Linux needs X11, not Wayland alone.
    </p>
    {#if interruptHotkeyError}
      <p class="err">Could not register shortcut: {interruptHotkeyError}</p>
    {/if}
  {/if}
</section>

<section class="card">
  <header class="card-head">
    <h2>HTTP API</h2>
  </header>
  <label class="toggle">
    Enable /api/webhook and /api/interrupt
    <input bind:checked={webhookEnabled} type="checkbox" />
  </label>
  <p class="hint">For external automation. The Test pane does not require this.</p>
</section>

<section class="card">
  <header class="card-head">
    <h2>Debug</h2>
    <label class="toggle toggle-head">
      {debug ? 'On' : 'Off'}
      <input bind:checked={debug} type="checkbox" />
    </label>
  </header>
  <p class="hint">When on, the app log and the OBS browser console record each chat line, command match, and speech step.</p>
</section>

{#if configPath}
  <p class="path">Settings file <code>{configPath}</code></p>
{/if}
</div>
<div class="pane-footer">
  <div class="actions">
    <button class="btn btn-primary" disabled={saving} type="button" onclick={onSave}>
      {saving ? 'Saving…' : 'Save changes'}
    </button>
  </div>
</div>
</div>
