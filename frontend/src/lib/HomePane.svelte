<script lang="ts">
  import type { home } from '../../wailsjs/go/models'

  interface Props {
    run: home.RunStatus | null;
    obs: home.OBSStatus | null;
    streamId: string;
    apiKey: string;
    starting: boolean;
    lookingUp: boolean;
    onStart: () => Promise<void>;
    onStop: () => Promise<void>;
    onInterrupt: () => Promise<void>;
    onLookup: () => Promise<void>;
    onCopyChat: () => void;
    onCopyOverlay: () => void;
    chatUrl: string;
    chatThemes: home.ChatTheme[];
    chatTheme: string;
    onChatTheme: (name: string) => Promise<void>;
    onRefreshThemes: () => Promise<void>;
    onOpenThemes: () => Promise<void>;
    interruptHotkeyEnabled: boolean;
    interruptHotkeyChord: string;
    interruptHotkeyError: string;
  }

  let {
    run,
    obs,
    streamId,
    apiKey,
    starting,
    lookingUp,
    onStart,
    onStop,
    onInterrupt,
    onLookup,
    onCopyChat,
    onCopyOverlay,
    chatUrl,
    chatThemes,
    chatTheme,
    onChatTheme,
    onRefreshThemes,
    onOpenThemes,
    interruptHotkeyEnabled,
    interruptHotkeyChord,
    interruptHotkeyError
  }: Props = $props();

  let hasApiKey = $derived(apiKey.trim() !== '')
  let lookupDisabled = $derived(lookingUp || !hasApiKey)
  let lookupHint = $derived(hasApiKey
    ? 'Finds the current live stream, or the next upcoming one. Skips finished videos.'
    : 'Find latest needs a YouTube API key. Set it in Configuration.')

  let youtubeLabel = $derived(!run
    ? 'Unknown'
    : run.connecting
      ? 'Connecting'
      : run.running
        ? 'Connected'
        : 'Stopped')

  let youtubeBadge = $derived(!run
    ? ''
    : run.connecting
      ? 'badge-warn'
      : run.running
        ? 'badge-ok'
        : '')

  let youtubeDetail = $derived(run && run.running
    ? (run.usingApiKey ? 'YouTube Data API v3' : 'No API key')
    : 'Start uses the stream ID saved in Configuration.')

  let quotaUnits = $derived(run && run.quotaUnits ? run.quotaUnits : 0)
  let quotaUnitsLimit = $derived(run && run.quotaUnitsLimit ? run.quotaUnitsLimit : 10000)
  let quotaSearch = $derived(run && run.quotaSearch ? run.quotaSearch : 0)
  let quotaSearchLimit = $derived(run && run.quotaSearchLimit ? run.quotaSearchLimit : 100)
  let quotaRemaining = $derived(Math.max(0, quotaUnitsLimit - quotaUnits))
  let quotaClass = $derived(quotaRemaining === 0 ? 'quota-danger' : quotaRemaining < 3600 ? 'quota-warn' : '')

  function themeLabel(t: home.ChatTheme): string {
    if (t.user && t.builtin) return `${t.name} · user override`
    if (t.user) return `${t.name} · user`
    return t.name
  }

  function fmtQuota(n: number): string {
    return n.toLocaleString('en-US')
  }
</script>

<section class="card">
  <header class="card-head">
    <h2>YouTube live chat</h2>
    <div class="status-cluster">
      <code class="stream-id" title={streamId || 'Set a stream ID in Configuration'}>{streamId || 'No stream ID'}</code>
      <span class="badge {youtubeBadge}">{youtubeLabel}</span>
    </div>
  </header>
  <p class="hint">{youtubeDetail}</p>
  {#if hasApiKey}
    <p class="hint quota {quotaClass}">
      Spent today: {fmtQuota(quotaUnits)} / {fmtQuota(quotaUnitsLimit)} units{#if quotaSearch > 0} · search {fmtQuota(quotaSearch)} / {fmtQuota(quotaSearchLimit)}{/if}
    </p>
    <p class="hint">Counts only this app. Each chat poll costs 5 units. The total resets at midnight Pacific Time. Other tools on the same Google project are not included.</p>
  {/if}
  {#if run && run.error}
    <p class="err">{run.error}</p>
  {/if}
  <div class="actions">
    <button class="btn btn-primary" disabled={starting || (run && (run.running || run.connecting))} type="button" onclick={onStart}>
      {run && run.connecting ? 'Connecting…' : 'Start'}
    </button>
    <button
      class="btn"
      disabled={lookupDisabled}
      title={hasApiKey ? 'Find the current live or upcoming stream' : 'A YouTube API key is required'}
      type="button"
      onclick={onLookup}
    >
      {lookingUp ? 'Finding…' : 'Find latest'}
    </button>
    <button class="btn" disabled={!run || (!run.running && !run.connecting)} type="button" onclick={onStop}>
      Stop
    </button>
  </div>
  <p class="hint">{lookupHint}</p>
</section>

<section class="card">
  <header class="card-head">
    <h2>Overlay speech</h2>
    <span class="badge {obs && obs.listening ? 'badge-ok' : 'badge-danger'}">{obs && obs.listening ? 'OBS ready' : 'OBS offline'}</span>
  </header>
  <p class="hint">Stops the line that is playing. Lines already waiting still play. Meme alerts keep going.</p>
  <div class="actions">
    <button class="btn" disabled={!obs || !obs.listening} type="button" onclick={onInterrupt}>
      Interrupt speech
    </button>
  </div>
  {#if interruptHotkeyEnabled && interruptHotkeyChord}
    <p class="hint">Global shortcut <kbd>{interruptHotkeyChord}</kbd> works even when OBS is fullscreen.</p>
  {/if}
  {#if interruptHotkeyError}
    <p class="err">Shortcut not active: {interruptHotkeyError}</p>
  {/if}
  {#if obs && !obs.listening}
    <p class="err">HTTP listener is down{obs.error ? ': ' + obs.error : ''}.</p>
  {/if}
</section>

{#if obs}
  <section class="card">
    <header class="card-head">
      <h2>OBS Browser Sources</h2>
      <span class="badge {obs.listening ? 'badge-ok' : 'badge-danger'}">{obs.listening ? 'Listening' : 'Offline'}</span>
    </header>
    {#if !obs.listening && obs.error}
      <p class="err">{obs.error}</p>
    {/if}
    <p class="url-row">
      <span>Chat</span>
      <code>{chatUrl || obs.chatUrl}</code>
      <button class="btn btn-small" type="button" onclick={onCopyChat}>Copy</button>
    </p>
    <div class="theme-row">
      <span>Theme</span>
      <select aria-label="Chat theme" value={chatTheme} onchange={(e) => onChatTheme(e.currentTarget.value)}>
        {#each chatThemes as t}
          <option value={t.name}>{themeLabel(t)}</option>
        {/each}
      </select>
      <button class="btn btn-small" title="Read the themes folder again" type="button" onclick={onRefreshThemes}>Refresh</button>
      <button class="btn btn-small" title="Open the user themes folder" type="button" onclick={onOpenThemes}>Open themes folder</button>
    </div>
    <p class="hint">The theme is saved. Open chat sources switch to it too. Add <code>autoupdate=false</code> to keep one fixed.</p>
    <p class="url-row">
      <span>Overlay</span>
      <code>{obs.overlayUrl}</code>
      <button class="btn btn-small" type="button" onclick={onCopyOverlay}>Copy</button>
    </p>
    <p class="hint">Do not use the index URL as an OBS source: <code>{obs.indexUrl}</code></p>
  </section>
{/if}
