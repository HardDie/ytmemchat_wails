<script lang="ts">
  import type { home } from '../../wailsjs/go/models'

  interface Props {
    testMessage: string;
    obs: home.OBSStatus | null;
    onSend: () => Promise<void>;
    onFlush: () => Promise<void>;
  }

  let {
    testMessage = $bindable(),
    obs,
    onSend,
    onFlush
  }: Props = $props();

  let canSend = $derived(!!(obs && obs.listening && testMessage.trim()))
  let canFlush = $derived(!!(obs && obs.listening))

  function submit(ev: SubmitEvent): void {
    ev.preventDefault()
    if (!canSend) {
      return
    }
    void onSend()
  }
</script>

<p class="lead">Injects one chat line into the same alerts and TTS path as YouTube. Start is not required.</p>

<section class="card">
  <header class="card-head">
    <h2>Payload</h2>
    <span class="badge {obs && obs.listening ? 'badge-ok' : 'badge-danger'}">{obs && obs.listening ? 'Ready' : 'OBS offline'}</span>
  </header>
  <form onsubmit={submit}>
    <label class="field">
      Message
      <input autocomplete="off" bind:value={testMessage} placeholder="@jump or hello" spellcheck="false" type="text" />
    </label>
    <p class="hint">Your command token plus a name plays an alert. Any other text is spoken. Enter sends. Flush chat clears on-screen chat lines only.</p>
    <div class="actions">
      <button class="btn btn-primary" disabled={!canSend} type="submit">
        Send
      </button>
      <button class="btn" disabled={!canFlush} onclick={() => void onFlush()} type="button">
        Flush chat
      </button>
    </div>
  </form>
  {#if obs && !obs.listening}
    <p class="err">HTTP listener is down{obs.error ? ': ' + obs.error : ''}.</p>
  {/if}
</section>
