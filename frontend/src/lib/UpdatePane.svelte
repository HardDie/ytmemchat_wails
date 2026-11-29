<script lang="ts">
  import type { update } from '../../wailsjs/go/models'

  interface Props {
    current: string;
    status: update.Status | null;
    busy: boolean;
    downloaded: boolean;
    progress?: { done: number; total: number } | null;
    onCheck: () => Promise<void>;
    onDownload: () => Promise<void>;
    onApply: () => Promise<void>;
    onOpen: () => void;
  }

  let {
    current,
    status,
    busy,
    downloaded,
    progress = null,
    onCheck,
    onDownload,
    onApply,
    onOpen
  }: Props = $props();

  let latest = $derived(status ? status.latest : '')
  let canDownload = $derived(!!(status && status.asset) && !busy)
  let known = $derived(!!progress && progress.total > 0)
  let percent = $derived(progress && known ? Math.min(100, Math.floor((progress.done / progress.total) * 100)) : 0)
  let verifying = $derived(known && !!progress && progress.done >= progress.total)

  function mb(n: number): string {
    return (n / (1 << 20)).toFixed(1)
  }

  let canApply = $derived(downloaded && !!(status && status.canInstall) && !busy)
</script>

<p class="lead">Checks GitHub Releases for a tagged build. Download verifies SHA-256. Install quits this window and replaces the app on disk.</p>

<section class="card">
  <header class="card-head">
    <h2>Version</h2>
    <span class="badge">{current || 'unknown'}</span>
  </header>
  {#if status}
    <p class="hint">Latest release: <strong>{latest}</strong></p>
    {#if status.same}
      <p class="ok">This build matches the latest release.</p>
    {:else if status.newer}
      <p class="hint">A newer release is available.</p>
    {:else}
      <p class="hint">This is a development build, so it has no release version. You can still download the latest archive.</p>
    {/if}
    {#if status.asset}
      <p class="hint">Archive: {status.asset}</p>
    {:else}
      <p class="err">No archive for this OS in that release.</p>
    {/if}
    {#if status.notes}
      <pre class="notes">{status.notes}</pre>
    {/if}
  {:else}
    <p class="hint">Click Check to query GitHub. Nothing is downloaded until you ask.</p>
  {/if}
  {#if progress}
    <div class="progress" role="progressbar" aria-valuemin={0} aria-valuemax={100} aria-valuenow={known ? percent : undefined}>
      <div class="progress-fill" class:indeterminate={!known} style="width: {known ? percent : 100}%"></div>
    </div>
    <p class="hint">
      {#if verifying}
        Verifying SHA-256…
      {:else if known}
        {percent}% · {mb(progress.done)} of {mb(progress.total)} MB
      {:else}
        {mb(progress.done)} MB downloaded
      {/if}
    </p>
  {/if}
  {#if downloaded}
    <p class="ok">Archive verified. Quit and install when you are ready (OBS chat will stop with the app).</p>
  {/if}
  {#if status && status.asset && !status.canInstall}
    <p class="err">This folder is not writable. Download the zip from GitHub and replace the app yourself.</p>
  {/if}
  <div class="actions">
    <button class="btn btn-primary" disabled={busy} type="button" onclick={() => void onCheck()}>
      {busy ? 'Working…' : 'Check'}
    </button>
    <button class="btn" disabled={!canDownload} type="button" onclick={() => void onDownload()}>
      Download
    </button>
    <button class="btn" disabled={!canApply} type="button" onclick={() => void onApply()}>
      Quit and install
    </button>
    <button class="btn" type="button" onclick={onOpen}>
      Open GitHub
    </button>
  </div>
</section>

<style>
  .progress {
    height: 6px;
    margin-top: 12px;
    border-radius: 3px;
    background: var(--border-strong);
    overflow: hidden;
  }

  .progress-fill {
    height: 100%;
    background: var(--accent);
    transition: width 0.1s linear;
  }

  .progress-fill.indeterminate {
    opacity: 0.5;
    animation: pulse 1.2s ease-in-out infinite;
  }

  @keyframes pulse {
    50% {
      opacity: 0.2;
    }
  }
</style>
