<script lang="ts">
  import { onMount } from 'svelte'
  import { AppVersion } from '../wailsjs/go/sidebar/Sidebar.js'
  import {
    ChatURLWithTheme,
    GetChatTheme,
    GetChatThemes,
    GetOBSStatus,
    GetRunStatus,
    InterruptTTS,
    LookupLatestStream,
    OpenThemesFolder,
    SetChatTheme,
    Start,
    Stop,
  } from '../wailsjs/go/home/Home.js'
  import {
    ConfigPath,
    GetSettings,
    PickCommandsFile,
    PickMediaDirectory,
    SaveSettings,
  } from '../wailsjs/go/configuration/Configuration.js'
  import { FlushChat, SendTestMessage } from '../wailsjs/go/test/Test.js'
  import { ApplyAndQuit, Check as CheckUpdate, Download as DownloadUpdate } from '../wailsjs/go/update/Update.js'
  import { configuration, home, update as updateModels } from '../wailsjs/go/models'
  import { BrowserOpenURL, ClipboardSetText, EventsOn } from '../wailsjs/runtime/runtime'
  import HomePane from './lib/HomePane.svelte'
  import ConfigPane from './lib/ConfigPane.svelte'
  import CommandsPane from './lib/CommandsPane.svelte'
  import TestPane from './lib/TestPane.svelte'
  import UpdatePane from './lib/UpdatePane.svelte'
  import Notifications from './lib/Notifications.svelte'
  import type { Notice, NoticeKind } from './lib/Notifications.svelte'

  type Page = 'home' | 'config' | 'commands' | 'test' | 'update'

  const titles: Record<Page, string> = {
    home: 'Home',
    config: 'Configuration',
    commands: 'Commands',
    test: 'Test message',
    update: 'Update',
  }

  let page: Page = $state('home')
  let streamId = $state('')
  let apiKey = $state('')
  let port = $state('8080')
  let listenLan = $state(false)
  let ttsEnabled = $state(false)
  let ttsVoiceName = $state('')
  let alertsEnabled = $state(false)
  let alertsToken = $state('@')
  let alertsMediaPath = $state('')
  let alertsCommandsFilePath = $state('')
  let alertsCommandsFileCustom = $state(false)
  let webhookEnabled = $state(false)
  let interruptHotkeyEnabled = $state(true)
  let interruptHotkeyChord = $state('Ctrl+Shift+I')
  let interruptHotkeyError = $state('')
  let apiKeyInKeychain = $state(false)
  let debug = $state(false)
  let testMessage = $state('')
  let configPath = $state('')
  let saving = $state(false)
  let starting = $state(false)
  let lookingUp = $state(false)
  let obs: home.OBSStatus | null = $state(null)
  let chatThemes: home.ChatTheme[] = $state([])
  let chatTheme = $state('default')
  let chatUrl = $state('')
  let run: home.RunStatus | null = $state(null)
  let appVersion = $state('')
  let updateStatus: updateModels.Status | null = $state(null)
  let updateBusy = $state(false)
  let updateDownloaded = $state(false)
  let updateProgress: { done: number; total: number } | null = $state(null)

  let notices: Notice[] = $state([])
  let noticeSeq = 0

  function notify(text: string, kind: NoticeKind = 'ok'): void {
    const id = ++noticeSeq
    notices = [{ id, text, kind }, ...notices]
  }

  function applyForm(s: configuration.SettingsForm): void {
    streamId = s.streamId ?? ''
    apiKey = s.apiKey ?? ''
    port = s.port || '8080'
    listenLan = !!s.listenLan
    ttsEnabled = !!s.ttsEnabled
    ttsVoiceName = s.ttsVoiceName ?? ''
    alertsEnabled = !!s.alertsEnabled
    alertsToken = s.alertsToken || '@'
    alertsMediaPath = s.alertsMediaPath ?? ''
    alertsCommandsFilePath = s.alertsCommandsFilePath ?? ''
    alertsCommandsFileCustom = !!s.alertsCommandsFileCustom
    webhookEnabled = !!s.webhookEnabled
    interruptHotkeyEnabled = s.interruptHotkeyEnabled !== false
    interruptHotkeyChord = s.interruptHotkeyChord || 'Ctrl+Shift+I'
    interruptHotkeyError = s.interruptHotkeyError ?? ''
    apiKeyInKeychain = !!s.apiKeyInKeychain
    debug = !!s.debug
  }

  function formPayload(): configuration.SettingsForm {
    return configuration.SettingsForm.createFrom({
      streamId,
      apiKey,
      port,
      listenLan,
      ttsEnabled,
      ttsVoiceName,
      alertsEnabled,
      alertsToken,
      alertsMediaPath,
      alertsCommandsFilePath,
      alertsCommandsFileCustom,
      webhookEnabled,
      interruptHotkeyEnabled,
      interruptHotkeyChord,
      debug,
    })
  }

  async function refreshOBS(): Promise<void> {
    obs = await GetOBSStatus()
    chatUrl = await ChatURLWithTheme(chatTheme)
  }

  async function refreshThemes(): Promise<void> {
    try {
      chatThemes = (await GetChatThemes()) ?? []
      chatTheme = (await GetChatTheme()) || 'default'
      chatUrl = await ChatURLWithTheme(chatTheme)
    } catch (e) {
      notify(String(e), 'err')
    }
  }

  async function pickChatTheme(name: string): Promise<void> {
    const prev = chatTheme
    chatTheme = name
    try {
      await SetChatTheme(name)
    } catch (e) {
      chatTheme = prev
      notify(String(e), 'err')
      return
    }
    try {
      chatUrl = await ChatURLWithTheme(name)
    } catch (e) {
      notify(String(e), 'err')
    }
  }

  async function openThemesFolder(): Promise<void> {
    try {
      await OpenThemesFolder()
    } catch (e) {
      notify(String(e), 'err')
    }
  }

  async function refreshRun(): Promise<void> {
    run = await GetRunStatus()
  }

  onMount(() => {
    const offPipeline = EventsOn('pipeline', (s: home.RunStatus) => {
      run = s
    })
    const offProgress = EventsOn('update:progress', (p: { done: number; total: number }) => {
      updateProgress = p
    })
    const quotaTick = window.setInterval(() => {
      GetRunStatus()
        .then((s) => {
          run = s
        })
        .catch(() => {
          /* keep last status */
        })
    }, 2000)
    void loadInitial()
    return () => {
      offPipeline()
      offProgress()
      window.clearInterval(quotaTick)
    }
  })

  async function loadInitial(): Promise<void> {
    try {
      const [s, path, ver] = await Promise.all([GetSettings(), ConfigPath(), AppVersion()])
      applyForm(s)
      configPath = path
      appVersion = ver || 'dev'
      await refreshOBS()
      await refreshRun()
      await refreshThemes()
    } catch (e) {
      notify(String(e), 'err')
    }
  }

  async function refreshImported(): Promise<void> {
    const s = await GetSettings()
    alertsMediaPath = s.alertsMediaPath ?? ''
    alertsCommandsFilePath = s.alertsCommandsFilePath ?? ''
    alertsCommandsFileCustom = !!s.alertsCommandsFileCustom
    await refreshOBS()
  }

  async function save(silent = false): Promise<boolean> {
    saving = true
    try {
      await SaveSettings(formPayload())
      applyForm(await GetSettings())
      await refreshOBS()
      await refreshRun()
      if (!silent) {
        notify('Settings saved')
      }
      return true
    } catch (e) {
      notify(String(e), 'err')
      try {
        await refreshOBS()
      } catch {
        /* keep save error */
      }
      return false
    } finally {
      saving = false
    }
  }

  async function start(): Promise<void> {
    starting = true
    try {
      if (!(await save(true))) {
        return
      }
      await Start()
      await refreshRun()
    } catch (e) {
      notify(String(e), 'err')
      await refreshRun()
    } finally {
      starting = false
    }
  }

  async function stop(): Promise<void> {
    await Stop()
    await refreshRun()
  }

  async function copy(url: string): Promise<void> {
    await ClipboardSetText(url)
    notify('URL copied')
  }

  function copyChat(): void {
    if (obs) copy(chatUrl || obs.chatUrl)
  }

  function copyOverlay(): void {
    if (obs) copy(obs.overlayUrl)
  }

  async function sendTest(): Promise<void> {
    try {
      await SendTestMessage(testMessage)
      notify('Test message sent')
    } catch (e) {
      notify(String(e), 'err')
    }
  }

  async function flushChat(): Promise<void> {
    try {
      await FlushChat()
      notify('Chat flushed')
    } catch (e) {
      notify(String(e), 'err')
    }
  }

  async function checkUpdate(): Promise<void> {
    updateBusy = true
    updateDownloaded = false
    try {
      updateStatus = await CheckUpdate()
      notify('Checked GitHub')
    } catch (e) {
      notify(String(e), 'err')
    } finally {
      updateBusy = false
    }
  }

  async function downloadUpdate(): Promise<void> {
    updateBusy = true
    updateDownloaded = false
    updateProgress = { done: 0, total: -1 }
    try {
      await DownloadUpdate()
      updateDownloaded = true
      notify('Archive verified')
    } catch (e) {
      notify(String(e), 'err')
    } finally {
      updateBusy = false
      updateProgress = null
    }
  }

  async function applyUpdate(): Promise<void> {
    updateBusy = true
    try {
      await ApplyAndQuit()
      notify('Installing…')
    } catch (e) {
      notify(String(e), 'err')
      updateBusy = false
    }
  }

  function openReleases(): void {
    const url = (updateStatus && updateStatus.url) || 'https://github.com/HardDie/ytmemchat_wails/releases'
    BrowserOpenURL(url)
  }

  async function interruptTTS(): Promise<void> {
    try {
      await InterruptTTS()
    } catch (e) {
      notify(String(e), 'err')
    }
  }

  async function lookupLatest(): Promise<void> {
    lookingUp = true
    try {
      const got = await LookupLatestStream(streamId, apiKey)
      if (got && got.streamId) {
        streamId = got.streamId
        const kind = got.kind === 'upcoming' ? 'upcoming' : 'live'
        notify(`Latest ${kind} stream: ${got.streamId}`)
      }
      await refreshRun()
    } catch (e) {
      notify(String(e), 'err')
    } finally {
      lookingUp = false
    }
  }

  async function pickYaml(): Promise<void> {
    try {
      const p = await PickCommandsFile()
      if (!p) {
        return
      }
      alertsCommandsFilePath = p
      alertsCommandsFileCustom = true
      await save()
    } catch (e) {
      notify(String(e), 'err')
    }
  }

  async function pickMedia(): Promise<void> {
    try {
      const p = await PickMediaDirectory()
      if (!p) {
        return
      }
      alertsMediaPath = p
      await save()
    } catch (e) {
      notify(String(e), 'err')
    }
  }

</script>

<div class="shell">
  <aside class="sidebar">
    <div class="brand">
      <div class="brand-name">ytmemchat</div>
      <div class="brand-sub">Operator console</div>
    </div>
    <nav class="panes" aria-label="Window panes">
      <button class="pane-btn" class:active={page === 'home'} type="button" onclick={() => { page = 'home' }}>Home</button>
      <button class="pane-btn" class:active={page === 'config'} type="button" onclick={() => { page = 'config' }}>Configuration</button>
      <button class="pane-btn" class:active={page === 'commands'} type="button" onclick={() => { page = 'commands' }}>Commands</button>
      <button class="pane-btn" class:active={page === 'test'} type="button" onclick={() => { page = 'test' }}>Test</button>
      <button class="pane-btn" class:active={page === 'update'} type="button" onclick={() => { page = 'update' }}>Update</button>
    </nav>
    {#if appVersion}
      <div class="sidebar-version" title={appVersion}>{appVersion}</div>
    {/if}
  </aside>

  <div class="workspace">
    <header class="toolbar">
      <h1>{titles[page]}</h1>
      <span class="toolbar-note">Not shown on stream</span>
    </header>

    <div class="content">
      {#if page === 'config'}
        <ConfigPane
          bind:streamId
          bind:apiKey
          bind:port
          bind:listenLan
          bind:ttsEnabled
          bind:ttsVoiceName
          bind:alertsEnabled
          bind:alertsToken
          bind:alertsMediaPath
          bind:alertsCommandsFilePath
          bind:alertsCommandsFileCustom
          bind:webhookEnabled
          bind:interruptHotkeyEnabled
          bind:interruptHotkeyChord
          interruptHotkeyError={interruptHotkeyError}
          {apiKeyInKeychain}
          bind:debug
          {saving}
          {configPath}
          onSave={async () => {
            await save()
          }}
          onLookup={lookupLatest}
          lookingUp={lookingUp}
          onPickYaml={pickYaml}
          onPickMedia={pickMedia}
        />
      {:else if page === 'commands'}
        <CommandsPane
          mediaPath={alertsMediaPath}
          commandsFilePath={alertsCommandsFilePath}
          token={alertsToken}
          canTest={!!(obs && obs.listening)}
          {alertsEnabled}
          {notify}
          onImported={refreshImported}
        />
      {:else if page === 'test'}
        <TestPane bind:testMessage {obs} onSend={sendTest} onFlush={flushChat} />
      {:else if page === 'update'}
        <UpdatePane current={appVersion} status={updateStatus} busy={updateBusy} downloaded={updateDownloaded} progress={updateProgress} onCheck={checkUpdate} onDownload={downloadUpdate} onApply={applyUpdate} onOpen={openReleases} />
      {:else}
        <HomePane {run} {obs} {streamId} {apiKey} {starting} {lookingUp} interruptHotkeyEnabled={interruptHotkeyEnabled} interruptHotkeyChord={interruptHotkeyChord} interruptHotkeyError={interruptHotkeyError} onStart={start} onStop={stop} onInterrupt={interruptTTS} onLookup={lookupLatest} onCopyChat={copyChat} onCopyOverlay={copyOverlay} {chatUrl} {chatThemes} {chatTheme} onChatTheme={pickChatTheme} onRefreshThemes={refreshThemes} onOpenThemes={openThemesFolder} />
      {/if}
    </div>

  </div>

  <Notifications bind:notices />
</div>
