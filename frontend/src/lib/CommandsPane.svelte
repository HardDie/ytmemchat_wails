<script lang="ts">
  import { onDestroy, onMount, tick } from 'svelte'
  import {
    ExportAlertCommands,
    GetAlertCommands,
    ImportAlertCommands,
    PickAlertMediaFile,
    PreviewAlert,
    SaveAlertCommands,
  } from '../../wailsjs/go/commands/Commands.js'
  import { commands as cmdModels } from '../../wailsjs/go/models'
  import { ClipboardSetText } from '../../wailsjs/runtime/runtime'
  import type { NoticeKind } from './Notifications.svelte'
  import CommandRow from './commands/CommandRow.svelte'
  import CommandSearch from './commands/CommandSearch.svelte'
  import IconButton from './commands/IconButton.svelte'
  import { joinAliases, splitAliases } from './commands/aliases'
  import { formatDecimal, optionalFloat } from './commands/decimal'
  import type { CommandFields } from './commands/types'

  interface Props {
    mediaPath: string;
    commandsFilePath: string;
    token: string;
    canTest: boolean;
    alertsEnabled: boolean;
    notify: (text: string, kind?: NoticeKind) => void;
    onImported?: () => Promise<void>;
  }

  let {
    mediaPath,
    commandsFilePath,
    token,
    canTest,
    alertsEnabled,
    notify,
    onImported = async () => {}
  }: Props = $props();

  let path = $state('')
  let rows: CommandFields[] = $state([])
  let saving = $state(false)
  let exporting = $state(false)
  let importing = $state(false)
  let loading = $state(false)
  let alive = true

  let hasMedia = $derived(mediaPath.trim() !== '')

  let confirmDelete = $state(-1)
  let namesTick = $state(0)
  let paneScroll: HTMLElement | undefined = $state()
  let query = $state('')

  function nameKey(name: string): string {
    return name.trim().toLowerCase()
  }

  function collectDuplicateNames(list: CommandFields[], tick: number): Set<string> {
    void tick
    const counts = new Map<string, number>()
    for (const row of list) {
      for (const word of [row.name, ...splitAliases(row.aliases)]) {
        const key = nameKey(word)
        if (key === '') {
          continue
        }
        counts.set(key, (counts.get(key) ?? 0) + 1)
      }
    }
    const dup = new Set<string>()
    for (const [key, n] of counts) {
      if (n > 1) {
        dup.add(key)
      }
    }
    return dup
  }

  let duplicateNames = $derived(collectDuplicateNames(rows, namesTick))
  let hasDuplicateNames = $derived(duplicateNames.size > 0)

  async function save(): Promise<void> {
    if (hasDuplicateNames) {
      return
    }
    saving = true
    try {
      const commands = rows.map((row, i) => {
        const name = row.name.trim()
        const file = row.file.trim()
        if (!name || !file) {
          throw new Error(`Command ${i + 1} needs a name and file`)
        }
        const item: { name: string; aliases?: string[]; file: string; volume?: number; scale?: number } = { name, file }
        const aliases = splitAliases(row.aliases)
        if (aliases.length > 0) {
          item.aliases = aliases
        }
        const volume = optionalFloat(row.volume, `Command ${name} volume`)
        const scale = optionalFloat(row.scale, `Command ${name} scale`)
        if (volume !== undefined) {
          item.volume = volume
        }
        if (scale !== undefined) {
          item.scale = scale
        }
        return item
      })
      await SaveAlertCommands(cmdModels.AlertCommandsFile.createFrom({ path, commands }))
      await load()
      notify('Commands saved')
    } catch (e) {
      notify(String(e), 'err')
    } finally {
      if (alive) {
        saving = false
      }
    }
  }

  async function addAndFocus(): Promise<void> {
    query = ''
    rows = [...rows, emptyRow()]
    await tick()
    const row = paneScroll?.querySelector<HTMLElement>('.command-row:last-child')
    const name = row?.querySelector<HTMLInputElement>('.command-main input')
    row?.scrollIntoView({ block: 'end' })
    name?.focus({ preventScroll: true })
  }

  function closeConfirm(): void {
    confirmDelete = -1
  }

  function requestDelete(i: number): void {
    confirmDelete = confirmDelete === i ? -1 : i
  }

  function confirmRemove(i: number): void {
    closeConfirm()
    rows = rows.filter((_, index) => index !== i)
  }

  onMount(() => {
    const onDoc = (ev: MouseEvent): void => {
      const target = ev.target
      if (target instanceof Element && target.closest('.command-actions')) {
        return
      }
      closeConfirm()
    }
    const onKey = (ev: KeyboardEvent): void => {
      if (ev.key === 'Escape') {
        closeConfirm()
      }
    }
    document.addEventListener('click', onDoc)
    document.addEventListener('keydown', onKey)
    void load()
    return () => {
      document.removeEventListener('click', onDoc)
      document.removeEventListener('keydown', onKey)
    }
  })

  onDestroy(() => {
    alive = false
    closeConfirm()
  })

  function cmp(a: string, b: string): number {
    return a.trim().localeCompare(b.trim(), undefined, { sensitivity: 'base', numeric: true })
  }

  function sortBy(field: 'name' | 'file'): void {
    closeConfirm()
    rows = [...rows].sort((a, b) => cmp(a[field], b[field]))
  }

  function rowMatches(row: CommandFields, raw: string): boolean {
    const q = raw.trim().toLowerCase()
    if (q === '') {
      return true
    }
    return row.name.toLowerCase().includes(q)
      || row.aliases.toLowerCase().includes(q)
      || row.file.toLowerCase().includes(q)
  }

  function onSearch(next: string): void {
    if (confirmDelete >= 0 && rows[confirmDelete] && !rowMatches(rows[confirmDelete], next)) {
      closeConfirm()
    }
  }

  function clearSearch(): void {
    query = ''
    closeConfirm()
  }

  let visibleRows = $derived(rows
    .map((row, i) => ({ row, i }))
    .filter(({ row }) => rowMatches(row, query)))

  function playableIndexes(list: CommandFields[]): number[] {
    const out: number[] = []
    list.forEach((row, i) => {
      if (row.file.trim()) {
        out.push(i)
      }
    })
    return out
  }

  let playable = $derived(playableIndexes(rows))
  let canPreview = $derived(canTest && alertsEnabled)
  let canPlayRandom = $derived(canPreview && playable.length > 0)
  let previewTitle = $derived(!alertsEnabled
    ? 'Alerts are off in Configuration'
    : !canTest
      ? 'OBS overlay is offline'
      : '')

  function prefixedLines(list: CommandFields[], prefix: string, tick: number): string[] {
    void tick
    const p = prefix.trim() || '@'
    const lines: string[] = []
    for (const row of list) {
      const name = row.name.trim()
      if (name === '') {
        continue
      }
      lines.push(p + name)
    }
    return lines
  }

  let copyLines = $derived(prefixedLines(rows, token, namesTick))

  async function exportCommands(): Promise<void> {
    exporting = true
    try {
      const saved = await ExportAlertCommands()
      if (!alive || !saved) {
        return
      }
      notify('Commands exported')
    } catch (e) {
      notify(String(e), 'err')
    } finally {
      if (alive) {
        exporting = false
      }
    }
  }

  async function importCommands(): Promise<void> {
    importing = true
    try {
      const dest = await ImportAlertCommands()
      if (!alive || !dest) {
        return
      }
      await onImported()
      await tick()
      await load()
      notify('Commands imported')
    } catch (e) {
      notify(String(e), 'err')
    } finally {
      if (alive) {
        importing = false
      }
    }
  }

  async function copyCommands(): Promise<void> {
    if (copyLines.length === 0) {
      return
    }
    try {
      await ClipboardSetText(copyLines.join('\n'))
      notify('Commands copied')
    } catch (e) {
      notify(String(e), 'err')
    }
  }

  function playRandom(): void {
    if (!canPlayRandom) {
      return
    }
    const index = playable[Math.floor(Math.random() * playable.length)]
    void testCommand(index)
  }

  function emptyRow(): CommandFields {
    return { name: '', aliases: '', file: '', volume: '', scale: '' }
  }

  function nameFromMediaPath(file: string): string {
    const base = (file.split('/').pop() ?? '').trim()
    const dot = base.lastIndexOf('.')
    if (dot <= 0) {
      return base
    }
    return base.slice(0, dot).trim()
  }

  async function load(): Promise<void> {
    closeConfirm()
    if (!commandsFilePath.trim()) {
      path = ''
      rows = []
      return
    }
    loading = true
    try {
      const got = await GetAlertCommands()
      if (!alive) {
        return
      }
      path = got.path ?? ''
      rows = (got.commands ?? []).map((c) => ({
        name: c.name ?? '',
        aliases: joinAliases(c.aliases),
        file: c.file ?? '',
        volume: c.volume == null ? '' : formatDecimal(c.volume),
        scale: c.scale == null ? '' : formatDecimal(c.scale),
      }))
    } catch (e) {
      if (!alive) {
        return
      }
      path = ''
      rows = []
      notify(String(e), 'err')
    } finally {
      if (alive) {
        loading = false
      }
    }
  }

  async function testCommand(index: number): Promise<void> {
    const row = rows[index]
    if (!row || !row.file.trim()) {
      notify('Command needs a file', 'err')
      return
    }
    try {
      const volume = row.volume.trim() ? Number(row.volume) : 1
      const scale = row.scale.trim() ? Number(row.scale) : 1
      await PreviewAlert(row.file.trim(), volume, scale)
      const label = row.name.trim()
      notify(label ? `Alert sent to overlay: ${label}` : 'Alert sent to overlay')
    } catch (e) {
      notify(String(e), 'err')
    }
  }

  async function pickFile(index: number): Promise<void> {
    try {
      const p = await PickAlertMediaFile(mediaPath)
      if (!p || !alive) {
        return
      }
      rows = rows.map((row, i) => {
        if (i !== index) {
          return row
        }
        const next = { ...row, file: p }
        if (row.name.trim() === '') {
          next.name = nameFromMediaPath(p)
        }
        return next
      })
      namesTick += 1
    } catch (e) {
      notify(String(e), 'err')
    }
  }

  let busy = $derived(loading || saving || exporting || importing)
  let saveTitle = $derived(hasDuplicateNames
    ? 'Fix duplicate command names or aliases before saving'
    : saving
      ? 'Saving…'
      : 'Save YAML')
</script>

<div class="pane-dock">
  <div class="pane-scroll" bind:this={paneScroll}>
    <p class="lead">Each command plays a clip on the overlay. Volume and scale can stay blank.</p>

    {#if !path}
      <section class="card">
        <header class="card-head">
          <h2>commands.yaml</h2>
          <span class="badge badge-warn">Not set</span>
        </header>
        <p class="hint">Set a media folder in Configuration, or turn on a custom commands.yaml path, then return here.</p>
        <p class="hint">Import unpacks a shared zip into a folder you choose.</p>
      </section>
    {:else}
      <section class="card">
        <header class="card-head">
          <h2>Commands</h2>
          <div class="status-cluster">
            <span class="badge">{rows.length}</span>
          </div>
        </header>
        <p class="path">File <code>{path}</code></p>
        {#if loading}
          <p class="hint">Loading…</p>
        {:else if rows.length === 0}
          <p class="hint">No commands yet. Add one, then save.</p>
        {:else}
          <div class="sort-row">
            <span>Sort by</span>
            <button class="btn btn-small" disabled={loading || saving} type="button" onclick={() => sortBy('name')}>Command</button>
            <button class="btn btn-small" disabled={loading || saving} type="button" onclick={() => sortBy('file')}>Filename</button>
            <CommandSearch bind:value={query} onChange={onSearch} onClear={clearSearch} />
          </div>
          {#if visibleRows.length === 0}
            <p class="hint">No commands match.</p>
          {:else}
            <div class="command-list">
              {#each visibleRows as { row, i } (i)}
                <CommandRow
                  bind:row={rows[i]}
                  duplicate={duplicateNames.has(nameKey(row.name))}
                  aliasDuplicate={splitAliases(row.aliases).some((a) => duplicateNames.has(nameKey(a)))}
                  {hasMedia}
                  confirmDelete={confirmDelete === i}
                  {canPreview}
                  {previewTitle}
                  onName={() => namesTick += 1}
                  onPick={() => pickFile(i)}
                  onPlay={() => { closeConfirm(); void testCommand(i) }}
                  onRequestDelete={() => requestDelete(i)}
                  onCancelDelete={() => { confirmDelete = -1 }}
                  onConfirmDelete={() => confirmRemove(i)}
                />
              {/each}
            </div>
          {/if}
        {/if}
      </section>
    {/if}
  </div>
  <div class="pane-footer">
    <div class="actions command-footer">
      <IconButton name="plus" label="Add command" disabled={loading || !path} onclick={addAndFocus} />
      <IconButton name="reload" label="Reload" disabled={busy || !path} onclick={() => void load()} />
      <IconButton
        name="save"
        primary
        label={saving ? 'Saving…' : 'Save YAML'}
        title={saveTitle}
        disabled={busy || hasDuplicateNames || !path}
        onclick={save}
      />
      <IconButton
        name="export"
        label={exporting ? 'Exporting…' : 'Export'}
        title={exporting ? 'Exporting…' : 'Export the saved commands and the media files they use'}
        disabled={busy || !path}
        onclick={() => void exportCommands()}
      />
      <IconButton
        name="import"
        label={importing ? 'Importing…' : 'Import'}
        title={importing ? 'Importing…' : 'Import a zip of commands and the media files they use'}
        disabled={busy}
        onclick={() => void importCommands()}
      />
      <div class="command-footer-end">
        <IconButton
          name="dice"
          label="Play random"
          title={previewTitle || (playable.length ? 'Play a random command on the OBS overlay' : 'Add a command with a file')}
          disabled={loading || !canPlayRandom}
          onclick={playRandom}
        />
        <IconButton
          name="copy"
          label="Copy commands"
          title={copyLines.length ? 'Copy each command with the token, one per line' : 'Add a command name first'}
          disabled={loading || copyLines.length === 0}
          onclick={() => void copyCommands()}
        />
      </div>
    </div>
  </div>
</div>

<style>
  .sort-row {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 10px;
    margin: 16px 0 14px;
    font-size: 12px;
    font-weight: 600;
    color: var(--muted);
  }

  .command-list {
    display: flex;
    flex-direction: column;
    gap: 16px;
    margin: 0 0 16px;
    min-width: 0;
    width: 100%;
    container-type: inline-size;
    container-name: commands;
  }

  .command-footer {
    flex-wrap: nowrap;
    align-items: center;
  }

  .command-footer-end {
    margin-left: auto;
    display: flex;
    gap: 8px;
  }
</style>
