import { useEffect, useMemo, useRef, useState } from 'react'
import { Events } from '@wailsio/runtime'
import { AppService } from '../bindings/github.com/imdake/travisher'
import type { PlanView, Settings, Status } from '../bindings/github.com/imdake/travisher'
import type { Media, Option } from '../bindings/github.com/imdake/travisher/internal/ffrun/models'
import type { FilterGraph, GraphEdge, GraphNode, Request } from '../bindings/github.com/imdake/travisher/internal/job/models'
import type { JobRow, Recent } from '../bindings/github.com/imdake/travisher/internal/store/models'
import { Icon, mediaIconName, pageIconName, type IconName } from './icons'
import appIcon from './assets/appicon.png'
import { useI18n } from './i18n'
import { LOCALES } from './i18n/match'
import { applyTheme, normalizeTheme, THEME_KEY } from './theme'

const repoHost = 'github.com/imdake/Travisher'

type Page = 'home' | 'transcode' | 'compress' | 'trim' | 'image' | 'merge' | 'audio' | 'subtitle' | 'picture' | 'info' | 'advanced' | 'filters' | 'import' | 'record' | 'queue' | 'settings'
type Preset = { id: string, name: string, task: string, request: string, builtin: boolean }
type Device = { id: string, name: string, kind: string }
type FilterStep = { name: string, params: Record<string, string> }

const tasks: Page[] = ['transcode', 'compress', 'trim', 'merge', 'audio', 'subtitle', 'image', 'picture']
const extras: Page[] = ['info', 'advanced', 'filters', 'import', 'record']

function defaults(): Request {
  return {
    task: 'transcode',
    inputs: [],
    transcode: { format: 'mp4', video: 'h264', crf: 20, resolution: 'source', hardware: false, audio: 'aac' },
    compress: { mode: 'quality', targetMB: 50, crf: 26, bitrateK: 2500, video: 'h264', speed: 'medium', resolution: 'source' },
    trim: { start: 0, end: 0, lossless: true, format: 'same' },
    image: { mode: 'convert', format: 'jpg', quality: 90, seconds: 5, fps: 30, gifFps: 12, gifWidth: 480 },
    merge: { mode: 'auto' },
    audio: { mode: 'extract', format: 'm4a' },
    subtitle: { mode: 'embed', path: '', format: 'mp4' },
    picture: { rotate: 'auto', scale: 'source', cropW: 0, cropH: 0, cropX: 0, cropY: 0, deshake: false },
    advanced: { maps: [], video: 'copy', audio: 'copy', vf: '', af: '', params: {}, format: 'mp4', filters: [] },
    graph: { nodes: [], edges: [] },
    custom: false,
  }
}

function fmtTime(sec: number) {
  if (!isFinite(sec) || sec < 0) sec = 0
  const m = Math.floor(sec / 60)
  const s = sec - m * 60
  return `${String(m).padStart(2, '0')}:${s.toFixed(1).padStart(4, '0')}`
}

function fmtSize(n: number) {
  if (!n) return ''
  if (n < 1024 * 1024) return `${Math.round(n / 1024)} KB`
  return `${(n / 1024 / 1024).toFixed(1)} MB`
}

// 关于页只显示简短版本号，去掉 ffmpeg -version 第一行里的构建地址。
function ffmpegLabel(version: string) {
  const match = version.match(/ffmpeg version\s+([^\s]+)/i)
  if (!match) return version
  return match[1].replace(/-https?:\/\/\S+$/i, '')
}

function statusText(s: string, dict: ReturnType<typeof useI18n>['dict']) {
  return ({ waiting: dict.queue.waiting, running: dict.queue.running, paused: dict.queue.paused, done: dict.queue.done, failed: dict.queue.failed, canceled: dict.queue.canceled, interrupted: dict.queue.interrupted } as Record<string, string>)[s] || s
}

function baseName(path: string) {
  const parts = path.split(/[/\\]/)
  return parts[parts.length - 1] || path
}

function fmtElapsed(sec: number) {
  if (!isFinite(sec) || sec < 0) sec = 0
  const s = Math.round(sec)
  const m = Math.floor(s / 60)
  const h = Math.floor(m / 60)
  if (h) return `${h}:${String(m % 60).padStart(2, '0')}:${String(s % 60).padStart(2, '0')}`
  return `${m}:${String(s % 60).padStart(2, '0')}`
}

function jobElapsed(j: JobRow, now: number) {
  if (!j.createdAt) return 0
  const end = j.status === 'waiting' || j.status === 'running' || j.status === 'paused' ? now : j.updatedAt
  return Math.max(0, end - j.createdAt)
}

function fmtWhen(unix: number, locale: string, today: string, yesterday: string) {
  if (!unix) return ''
  const d = new Date(unix * 1000)
  const now = new Date()
  if (d.toDateString() === now.toDateString()) return today
  const yest = new Date(now)
  yest.setDate(now.getDate() - 1)
  if (d.toDateString() === yest.toDateString()) return yesterday
  return new Intl.DateTimeFormat(locale, { month: 'short', day: 'numeric' }).format(d)
}

function statusTone(s: string) {
  if (s === 'running' || s === 'paused') return 'run'
  if (s === 'waiting') return 'wait'
  if (s === 'done') return 'ok'
  if (s === 'failed' || s === 'canceled' || s === 'interrupted') return 'bad'
  return ''
}

// 去掉 Wails 错误前缀，提示里只保留可读原因。
function errText(e: unknown) {
  return String(e).replace(/^(RuntimeError|Error):\s*/, '')
}

function presetLabel(p: Preset, dict: ReturnType<typeof useI18n>['dict']) {
  if (p.id === 'builtin-transcode') return dict.preset.mp4
  if (p.id === 'builtin-compress') return dict.preset.compress
  if (p.id === 'builtin-audio') return dict.preset.audio
  return p.name
}

function statusIcon(s: string): IconName {
  if (s === 'running') return 'play'
  if (s === 'paused') return 'pause'
  if (s === 'waiting') return 'clock'
  if (s === 'done') return 'check'
  if (s === 'failed') return 'warn'
  return 'x'
}

function FileThumb({ src, kind, tall }: { src?: string, kind: IconName, tall?: boolean }) {
  return (
    <div className="thumb">
      {src ? <img src={src} alt="" /> : <Icon name={kind} size={tall ? 22 : 16} />}
    </div>
  )
}

function videoCount(files: Media[]) {
  return files.filter(f => f.hasVideo && !f.isImage).length
}

// 没有文件时仍可进入任务页；开始按钮按任务所需文件判断。
function canStartTask(page: Page, files: Media[], req: Request) {
  if (page === 'merge') return videoCount(files) >= 2
  if (page === 'subtitle') {
    const videos = files.filter(f => f.hasVideo)
    if (!videos.length) return false
    if (req.subtitle.path) return true
    if (files.some(f => f.hasSubtitle && !f.hasVideo)) return true
    return videos.some(f => f.hasSubtitle)
  }
  return files.length > 0
}

function emptyDropText(page: Page, dict: ReturnType<typeof useI18n>['dict']) {
  if (page === 'merge') return dict.work.dropMerge
  if (page === 'subtitle') return dict.work.dropSubtitle
  if (page === 'image') return dict.work.dropImage
  if (page === 'audio') return dict.work.dropAudio
  return dict.work.dropFile
}

// 空任务页和首页共用的拖入区，点击也可选择文件。
function DropZone({ title, hint, inset, onPick }: { title: string, hint: string, inset?: boolean, onPick: () => void }) {
  return (
    <button className={`drop${inset ? ' inset' : ''}`} data-file-drop-target onClick={onPick}>
      <span className="dropico"><Icon name="down" /></span>
      <strong>{title}</strong>
      <span className="dim">{hint}</span>
    </button>
  )
}

export default function App() {
  const { dict, t, tb, locale, pref, setPref } = useI18n()
  const [page, setPage] = useState<Page>('home')
  const [status, setStatus] = useState<Status | null>(null)
  const [files, setFiles] = useState<Media[]>([])
  const [sel, setSel] = useState(0)
  const [req, setReq] = useState<Request>(defaults)
  const [plans, setPlans] = useState<PlanView[]>([])
  const [preview, setPreview] = useState('')
  const [jobs, setJobs] = useState<JobRow[]>([])
  const [settings, setSettings] = useState<Settings>({ ffmpegPath: '', concurrency: 1, language: 'system', theme: 'system' })
  const [cmdOpen, setCmdOpen] = useState(false)
  const [toast, setToast] = useState('')
  const [log, setLog] = useState('')
  const [keyAt, setKeyAt] = useState<number | null>(null)
  const [presets, setPresets] = useState<Preset[]>([])
  const [importText, setImportText] = useState('')
  const [importPlan, setImportPlan] = useState<PlanView | null>(null)
  const [devices, setDevices] = useState<Device[]>([])
  const [screen, setScreen] = useState('')
  const [mic, setMic] = useState('')
  const [streamURL, setStreamURL] = useState('')
  const [live, setLive] = useState(false)
  const [liveNote, setLiveNote] = useState('')
  const [filterName, setFilterName] = useState('scale')
  const [filterQuery, setFilterQuery] = useState('')
  const [filterHits, setFilterHits] = useState<{ name: string, help: string }[]>([])
  const [updateNote, setUpdateNote] = useState('')
  const [thumbs, setThumbs] = useState<string[]>([])
  const [wave, setWave] = useState('')
  const [clip, setClip] = useState('')
  const [playing, setPlaying] = useState(false)
  const [cmdEdit, setCmdEdit] = useState('')
  const [askClose, setAskClose] = useState(false)
  const [aboutOpen, setAboutOpen] = useState(false)
  const [usageOpen, setUsageOpen] = useState(false)
  const [appVersion, setAppVersion] = useState('0.1.0')
  const [trial, setTrial] = useState<{ before: string, after: string, estimateMB: number, note: string } | null>(null)
  const [recent, setRecent] = useState<Recent[]>([])
  const [favorites, setFavorites] = useState<string[]>([])
  const [encOpts, setEncOpts] = useState<Option[]>([])
  const [optQuery, setOptQuery] = useState('')
  const [onlyChanged, setOnlyChanged] = useState(false)
  const [playhead, setPlayhead] = useState(0)
  const [now, setNow] = useState(() => Date.now() / 1000)
  const [fileThumbs, setFileThumbs] = useState<Record<string, string>>({})
  const toastTimer = useRef<number>()
  const logBox = useRef<HTMLDivElement>(null)
  const aboutClose = useRef<HTMLButtonElement>(null)
  const usageClose = useRef<HTMLButtonElement>(null)

  const current = files[sel]
  const plan = page === 'merge' ? plans[0] : page === 'import' ? importPlan : plans[sel]
  const refreshPresets = () => AppService.Presets().then(rows => setPresets((rows || []) as Preset[])).catch(() => {})

  const say = (msg: string) => {
    setToast(msg)
    window.clearTimeout(toastTimer.current)
    toastTimer.current = window.setTimeout(() => setToast(''), 4000)
  }

  const refreshJobs = () => AppService.Jobs().then(rows => setJobs(rows || [])).catch(() => {})

  useEffect(() => {
    AppService.Status().then(setStatus).catch(err => say(tb(errText(err))))
    AppService.Settings().then(next => {
      const language = next.language || 'system'
      const theme = normalizeTheme(next.theme)
      setSettings({ ...next, language, theme })
      setPref(language === 'system' ? 'system' : language as typeof pref)
      const resolved = applyTheme(theme)
      void AppService.SetWindowTheme(resolved).catch(() => {})
    }).catch(() => {})
    refreshJobs()
    refreshPresets()
    AppService.Recent().then(rows => setRecent(rows || [])).catch(() => {})
    AppService.Favorites().then(rows => setFavorites(rows || [])).catch(() => {})
    AppService.LoadStreamKey().then(url => { if (url) setStreamURL(url) }).catch(() => {})
    AppService.Version().then(setAppVersion).catch(() => {})
    const offStatus = Events.On('status', (ev) => setStatus(ev.data as Status))
    const offJob = Events.On('job', () => { refreshJobs() })
    const offClose = Events.On('ask-close', () => setAskClose(true))
    const mq = window.matchMedia('(prefers-color-scheme: dark)')
    const onTheme = () => {
      if (normalizeTheme(localStorage.getItem(THEME_KEY)) !== 'system') return
      const resolved = applyTheme('system')
      void AppService.SetWindowTheme(resolved).catch(() => {})
    }
    mq.addEventListener('change', onTheme)
    const offDrop = Events.On('files-dropped', (ev) => {
      const paths = (ev.data as string[]) || []
      if (paths.length) void addPaths(paths)
    })
    const offMenuOpen = Events.On('menu-open', () => { void pick() })
    const offMenuPage = Events.On('menu-page', (ev) => {
      const next = String(ev.data || '')
      if (next === 'home' || next === 'queue' || next === 'settings') { setPage(next); return }
      if (tasks.includes(next as Page) || extras.includes(next as Page)) openTask(next as Page)
    })
    const offMenuAbout = Events.On('menu-about', () => { setUsageOpen(false); setAboutOpen(true) })
    const offMenuUsage = Events.On('menu-usage', () => { setAboutOpen(false); setUsageOpen(true) })
    const onAboutKey = (ev: KeyboardEvent) => {
      if (ev.key !== 'Escape') return
      setAboutOpen(false)
      setUsageOpen(false)
    }
    window.addEventListener('keydown', onAboutKey)
    const timer = window.setInterval(() => {
      AppService.Status().then(st => setStatus(prev => prev?.ready === st.ready && prev?.scanning === st.scanning ? prev : st)).catch(() => {})
    }, 1500)
    return () => { offStatus(); offJob(); offDrop(); offClose(); offMenuOpen(); offMenuPage(); offMenuAbout(); offMenuUsage(); window.removeEventListener('keydown', onAboutKey); mq.removeEventListener('change', onTheme); window.clearInterval(timer) }
  }, [])

  useEffect(() => {
    if (aboutOpen) aboutClose.current?.focus()
    else if (usageOpen) usageClose.current?.focus()
  }, [aboutOpen, usageOpen])

  const addPaths = async (paths: string[]) => {
    const media = await AppService.Probe(paths)
    setFiles(prev => {
      const seen = new Set(prev.map(f => f.path))
      const next = [...prev]
      for (const m of media || []) if (!seen.has(m.path)) next.push(m)
      return next
    })
  }

  useEffect(() => {
    if (!files.length) {
      setSel(0)
      setPlans([])
      return
    }
    if (sel >= files.length) setSel(files.length - 1)
  }, [files.length, sel])

  useEffect(() => {
    if (!current || !(tasks.includes(page) || page === 'advanced' || page === 'filters')) return
    const next = { ...req, task: page === 'filters' ? 'advanced' : page, inputs: files.map(f => f.path) }
    if (page === 'trim' && next.trim.end <= next.trim.start && current.duration > 0) {
      next.trim = { ...next.trim, start: 0, end: current.duration }
      setReq(next)
    }
    const handle = window.setTimeout(() => {
      AppService.Plan(next).then(rows => setPlans(rows || [])).catch(err => say(tb(errText(err))))
    }, 200)
    return () => window.clearTimeout(handle)
  }, [req, files, page, current?.path])

  useEffect(() => {
    if (!current || (!current.hasVideo && !current.isImage)) { setPreview(''); return }
    const at = page === 'trim' ? playhead : Math.min(1, current.duration || 0)
    let alive = true
    const handle = window.setTimeout(() => {
      AppService.Preview(current.path, at).then(url => { if (alive) setPreview(url) }).catch(() => { if (alive) setPreview('') })
    }, 200)
    return () => { alive = false; window.clearTimeout(handle) }
  }, [current?.path, page, playhead, current?.duration])

  useEffect(() => {
    if (page !== 'trim' || !current || !req.trim.lossless) { setKeyAt(null); return }
    AppService.KeyframeBefore(current.path, req.trim.start).then(setKeyAt).catch(() => setKeyAt(null))
  }, [page, current?.path, req.trim.start, req.trim.lossless])

  useEffect(() => {
    setPlayhead(0)
  }, [current?.path])

  useEffect(() => {
    let alive = true
    const missing = files.filter(f => !f.error && (f.hasVideo || f.isImage))
    Promise.all(missing.map(async f => {
      try {
        const url = await AppService.Preview(f.path, f.isImage ? 0 : Math.min(1, f.duration || 0))
        return [f.path, url] as const
      } catch {
        return [f.path, ''] as const
      }
    })).then(rows => {
      if (!alive) return
      setFileThumbs(prev => {
        const next = { ...prev }
        for (const [path, url] of rows) if (url) next[path] = url
        return next
      })
    })
    return () => { alive = false }
  }, [files])

  useEffect(() => {
    if (!current || current.isImage) { setThumbs([]); setWave(''); return }
    AppService.Timeline(current.path, current.duration).then(rows => setThumbs(rows || [])).catch(() => setThumbs([]))
    if (current.hasAudio) AppService.Waveform(current.path).then(setWave).catch(() => setWave(''))
    else setWave('')
  }, [current?.path])

  // 进入队列时重新检查输出文件是否还在。
  useEffect(() => {
    if (page === 'queue') refreshJobs()
  }, [page])

  useEffect(() => {
    if (!log) return
    logBox.current?.scrollIntoView({ block: 'start' })
  }, [log])

  useEffect(() => {
    if (!jobs.some(j => j.status === 'waiting' || j.status === 'running' || j.status === 'paused')) return
    setNow(Date.now() / 1000)
    const id = window.setInterval(() => setNow(Date.now() / 1000), 1000)
    return () => window.clearInterval(id)
  }, [jobs])

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const tag = (e.target as HTMLElement)?.tagName
      if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return
      if ((e.metaKey || e.ctrlKey) && e.key === 'Enter') { e.preventDefault(); start(false); return }
      if (e.key === ' ') { e.preventDefault(); playClip(); return }
      if (page === 'trim' && current) {
        const at = Math.round(Math.max(0, Math.min(playhead, current.duration || 0)) * 1000) / 1000
        if (e.key === 'i' || e.key === 'I') setReq(r => ({ ...r, trim: { ...r.trim, start: at } }))
        if (e.key === 'o' || e.key === 'O') setReq(r => ({ ...r, trim: { ...r.trim, end: at } }))
        if (e.key === 'ArrowLeft') { e.preventDefault(); setPlayhead(h => Math.round(Math.max(0, h - 1 / 30) * 1000) / 1000) }
        if (e.key === 'ArrowRight') { e.preventDefault(); setPlayhead(h => Math.round(Math.min(current.duration || 0, h + 1 / 30) * 1000) / 1000) }
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [page, current?.path, current?.duration, files, req, plan, playhead])

  useEffect(() => {
    const name = req.advanced?.video
    if (page !== 'advanced' || !name || name === 'copy') { setEncOpts([]); return }
    AppService.ComponentOptions('encoder', name).then(rows => setEncOpts(rows || [])).catch(() => setEncOpts([]))
  }, [page, req.advanced?.video])

  const activeCount = jobs.filter(j => j.status === 'waiting' || j.status === 'running' || j.status === 'paused').length

  const ready = canStartTask(page, files, req)

  // 先进入任务页，文件可以随后再加。
  const openTask = (task: Page) => {
    if (tasks.includes(task) || task === 'advanced' || task === 'filters') {
      setReq(r => ({ ...r, task: task === 'filters' ? 'advanced' : task }))
    }
    setPage(task)
  }

  const pick = async () => {
    const paths = await AppService.PickFiles()
    if (paths?.length) await addPaths(paths)
  }

  const start = async (goQueue: boolean) => {
    if (!ready) return
    if (plan?.blocks?.length) { say(tb(plan.blocks[0])); return }
    try {
      const inputs = page === 'subtitle' ? files.filter(f => f.hasVideo).map(f => f.path).concat(files.filter(f => f.hasSubtitle && !f.hasVideo).map(f => f.path)) : files.map(f => f.path)
      const task = page === 'filters' ? 'advanced' : page
      await AppService.Enqueue({ ...req, task, inputs })
      await refreshJobs()
      AppService.Recent().then(rows => setRecent(rows || [])).catch(() => {})
      say(dict.work.queued)
      if (goQueue) setPage('queue')
    } catch (err) {
      say(tb(errText(err)))
    }
  }

  const playClip = async () => {
    if (!current) return
    if (playing) { setPlaying(false); setClip(''); return }
    try {
      const url = await AppService.PreviewClip(current.path, page === 'trim' ? req.trim.start : 0)
      setClip(url)
      setPlaying(true)
    } catch (e) { say(tb(errText(e))) }
  }

  const title = useMemo(() => ({ home: dict.nav.home, queue: dict.nav.queue, settings: dict.nav.settings, ...dict.task }[page]), [page, dict])

  useEffect(() => {
    if (page !== 'record') return
    AppService.Devices().then(rows => {
      const list = (rows || []) as Device[]
      setDevices(list)
      const firstScreen = list.find(d => d.kind === 'screen')
      const firstMic = list.find(d => d.kind === 'mic' && /MacBook|Built-in|内建|内置/.test(d.name)) || list.find(d => d.kind === 'mic')
      if (firstScreen && !screen) setScreen(firstScreen.id)
      if (firstMic && !mic) setMic(firstMic.id)
    }).catch(err => say(tb(errText(err))))
    const timer = window.setInterval(() => { AppService.LiveRunning().then(setLive).catch(() => {}) }, 800)
    return () => window.clearInterval(timer)
  }, [page])

  useEffect(() => {
    if (page !== 'import') return
    const handle = window.setTimeout(() => {
      if (!importText.trim()) { setImportPlan(null); return }
      AppService.ParseImport(importText).then(setImportPlan).catch(err => setImportPlan({ input: '', name: '', output: '', command: '', commands: [], warnings: [], blocks: [errText(err)], estimateMB: 0, note: '', duration: 0 }))
    }, 180)
    return () => window.clearTimeout(handle)
  }, [importText, page])

  useEffect(() => {
    if (page !== 'filters') return
    AppService.Components('filter', filterQuery).then(rows => setFilterHits((rows || []).map(r => ({ name: r.name, help: r.help })))).catch(() => setFilterHits([]))
  }, [page, filterQuery])

  const moveFile = (dir: number) => {
    setFiles(prev => {
      const next = [...prev]
      const j = sel + dir
      if (j < 0 || j >= next.length) return prev
      ;[next[sel], next[j]] = [next[j], next[sel]]
      return next
    })
    setSel(i => Math.max(0, Math.min(files.length - 1, i + dir)))
  }

  const applyPreset = (id: string) => {
    const p = presets.find(x => x.id === id)
    if (!p) return
    try {
      const parsed = JSON.parse(p.request) as Partial<Request>
      setReq(r => ({ ...defaults(), ...parsed, inputs: files.map(f => f.path) }))
      if (parsed.task && tasks.includes(parsed.task as Page)) setPage(parsed.task as Page)
    } catch {
      say(dict.form.presetFail)
    }
  }

  return (
    <div className="app" data-file-drop-target>
      <nav className="side">
        <div className="drag" />
        <div className="brand"><span className="mark"><img src={appIcon} alt="" /></span>Travisher</div>
        <button className={`nav ${page === 'home' ? 'on' : ''}`} onClick={() => setPage('home')}><Icon name="home" />{dict.nav.home}</button>
        <h4>{dict.nav.quick}</h4>
        {tasks.map(k => (
          <button key={k} className={`nav ${page === k ? 'on' : ''}`} onClick={() => openTask(k)}>
            <Icon name={pageIconName(k)} />{dict.task[k as keyof typeof dict.task]}
          </button>
        ))}
        <h4>{dict.nav.more}</h4>
        {extras.map(k => (
          <button key={k} className={`nav ${page === k ? 'on' : ''}`} onClick={() => openTask(k)}><Icon name={pageIconName(k)} />{dict.task[k as keyof typeof dict.task]}</button>
        ))}
        <span className="grow" />
        <button className={`nav ${page === 'queue' ? 'on' : ''}`} onClick={() => setPage('queue')}><Icon name="queue" />{dict.nav.queue}{activeCount ? <b>{activeCount}</b> : null}</button>
        <button className={`nav ${page === 'settings' ? 'on' : ''}`} onClick={() => setPage('settings')}><Icon name="set" />{dict.nav.settings}</button>
      </nav>
      <section className="main">
        <header className="bar">
          <h1><Icon name={pageIconName(page)} />{title}</h1>
          <span className="grow" />
          <span className={`pill ${status?.ready ? 'ok' : status?.error ? 'bad' : ''}`}><i />{status?.ready ? t(dict.status.encoders, { n: status.encoders }) : tb(status?.error || '') || dict.status.preparing}</span>
        </header>
        <div className="page">
          {page === 'home' && (
            <div className="scroll">
              <DropZone title={dict.home.dropTitle} hint={dict.home.dropHint} onPick={pick} />
              {recent.length > 0 && (
                <>
                  <div className="sec"><Icon name="clock" /><h2>{dict.home.recent}</h2></div>
                  <div className="list">
                    {recent.map(r => (
                      <button key={r.id} className="li" style={{ width: '100%', border: 0, background: 'none', textAlign: 'left' }} onClick={() => {
                        try {
                          const parsed = JSON.parse(r.request) as Partial<Request>
                          setReq(x => ({ ...defaults(), ...parsed, inputs: files.map(f => f.path) }))
                          if (parsed.task && (tasks.includes(parsed.task as Page) || extras.includes(parsed.task as Page))) setPage(parsed.task as Page)
                        } catch { say(dict.home.recentFail) }
                      }}>
                        <span className="kind"><Icon name={pageIconName(r.task)} /></span>
                        <span className="grow cut">{tb(r.title)}</span>
                        <span className="faint">{fmtWhen(r.usedAt, locale, dict.time.today, dict.time.yesterday)}</span>
                      </button>
                    ))}
                  </div>
                </>
              )}
              {files.length > 0 && (
                <>
                  <div className="row" style={{ marginTop: 22 }}>
                    <h2 style={{ margin: 0 }}>{t(dict.home.added, { n: files.length })}</h2>
                    <span className="grow" />
                    <button className="btn" onClick={() => { setFiles([]); setPlans([]); setSel(0) }}><Icon name="trash" />{dict.home.clear}</button>
                    <button className="btn" onClick={pick}><Icon name="plus" />{dict.home.addMore}</button>
                  </div>
                  <div className="list" style={{ marginTop: 10 }}>
                    {files.map(f => (
                      <div className="li" key={f.path}>
                        <FileThumb src={fileThumbs[f.path]} kind={mediaIconName(f)} />
                        <strong className="grow cut" style={{ fontWeight: 500 }}>{f.name}</strong>
                        <span className="dim num">{f.error ? tb(f.error) : (f.isImage ? t(dict.home.imageMeta, { w: f.width || 0, h: f.height || 0, size: fmtSize(f.size) }) : f.hasSubtitle && !f.hasVideo ? t(dict.home.subtitleMeta, { size: fmtSize(f.size) }) : `${fmtTime(f.duration)} · ${f.width || '-'}×${f.height || '-'} · ${fmtSize(f.size)}`)}</span>
                      </div>
                    ))}
                  </div>
                </>
              )}
              <div className="sec"><Icon name="sliders" /><h2>{dict.home.chooseTask}</h2></div>
              <div className="tasks">
                {(['transcode', 'compress', 'trim', 'merge', 'audio', 'subtitle', 'image', 'picture', 'info', 'advanced', 'filters'] as Page[]).map(k => (
                  <button key={k} className="task" onClick={() => openTask(k)}><span className="ico"><Icon name={pageIconName(k)} /></span><span><strong>{dict.task[k as keyof typeof dict.task]}</strong><span>{dict.taskHint[k as keyof typeof dict.taskHint]}</span></span></button>
                ))}
                <button className="task" onClick={() => setPage('import')}><span className="ico"><Icon name="import" /></span><span><strong>{dict.task.import}</strong><span>{dict.taskHint.import}</span></span></button>
                <button className="task" onClick={() => setPage('record')}><span className="ico"><Icon name="record" /></span><span><strong>{dict.task.record}</strong><span>{dict.taskHint.record}</span></span></button>
              </div>
            </div>
          )}

          {(tasks.includes(page) || page === 'advanced' || page === 'filters') && (
            <>
              {plan?.blocks?.length ? <div className="banner">{plan.blocks.map(tb).join('；')}</div> : null}
              {plan?.warnings?.length ? <div className="banner warn">{plan.warnings.map(tb).join('；')}</div> : null}
              <div className="work">
                <aside className="files">
                  {files.length === 0 && <div className="empty-files">{dict.work.noFiles}</div>}
                  {files.map((f, i) => (
                    <button key={f.path} className={`file ${i === sel ? 'on' : ''}`} onClick={() => setSel(i)}>
                      <FileThumb src={fileThumbs[f.path]} kind={mediaIconName(f)} tall />
                      <div className="cut">{page === 'merge' ? `${i + 1}. ` : ''}{f.name}</div>
                      <small className="num">{f.isImage ? `${f.width}×${f.height}` : fmtTime(f.duration)} · {fmtSize(f.size)}</small>
                    </button>
                  ))}
                  <button className="btn bare" onClick={pick}><Icon name="plus" />{dict.work.addFiles}</button>
                  {page === 'merge' && files.length > 1 && (
                    <div className="row">
                      <button className="btn bare" onClick={() => moveFile(-1)}><Icon name="up" />{dict.work.moveUp}</button>
                      <button className="btn bare" onClick={() => moveFile(1)}><Icon name="down" />{dict.work.moveDown}</button>
                    </div>
                  )}
                </aside>
                <div className="center">
                  {!files.length ? (
                    <div className="stage">
                      <DropZone inset title={emptyDropText(page, dict)} hint={dict.work.dropHint} onPick={pick} />
                    </div>
                  ) : (
                    <>
                      <div className="stage">
                        <div className="frame">{clip ? <video src={clip} autoPlay controls style={{ maxWidth: '100%', maxHeight: 'min(52vh, 520px)' }} /> : preview ? <img src={preview} alt={dict.work.preview} /> : <div className="empty"><Icon name={current?.isImage ? 'image' : current?.hasAudio && !current?.hasVideo ? 'audio' : 'film'} size={32} /><span>{current ? dict.work.noPreview : dict.work.noFiles}</span></div>}</div>
                      </div>
                      {thumbs.length > 0 && <div className="thumbs">{thumbs.map((src, i) => <img key={i} src={src} alt="" />)}</div>}
                      {wave && <img className="wave" src={wave} alt={dict.work.wave} />}
                      <div className="ops">
                        <div className="row">
                          <button className="btn" disabled={!current} onClick={playClip}><Icon name={playing ? 'stop' : 'play'} />{playing ? dict.work.stopPreview : dict.work.playClip}</button>
                          {current && <button className="btn" onClick={() => AppService.OpenPath(current.path).catch(e => say(tb(errText(e))))}><Icon name="open" />{dict.work.openSystem}</button>}
                        </div>
                        <div className="row">
                          {(page === 'compress' || page === 'transcode') && <button className="btn" disabled={!files.length} onClick={async () => {
                            try { setTrial(await AppService.Trial({ ...req, task: page, inputs: files.map(f => f.path) })) } catch (e) { say(tb(errText(e))) }
                          }}><Icon name="clock" />{dict.work.trial}</button>}
                          {page !== 'advanced' && <button className="btn" disabled={!files.length} onClick={async () => {
                            const next = await AppService.ToAdvanced({ ...req, task: page, inputs: files.map(f => f.path) })
                            setReq(next)
                            setPage('advanced')
                          }}><Icon name="sliders" />{dict.work.toAdvanced}</button>}
                          {current && <button className="btn" onClick={() => {
                            const ov = { ...(req.overrides || {}), [current.path]: { ...req, inputs: [current.path] } }
                            setReq({ ...req, overrides: ov })
                            say(dict.work.savedOverride)
                          }}><Icon name="file" />{dict.work.onlyThis}</button>}
                          {current && req.overrides?.[current.path] ? <span className="hint">{dict.work.usingOverride}</span> : null}
                        </div>
                      </div>
                      {trial && <div className="trial"><img src={trial.before} alt={dict.work.before} /><img src={trial.after} alt={dict.work.after} /><span className="dim">{tb(trial.note)}{trial.estimateMB ? t(dict.work.aboutMB, { n: trial.estimateMB.toFixed(1) }) : ''}</span></div>}
                      {page === 'trim' && current && (
                        <div className="trim">
                          <label>{dict.work.startSec}<input type="number" min={0} step={0.1} value={req.trim.start} onChange={e => setReq({ ...req, trim: { ...req.trim, start: Number(e.target.value) } })} /></label>
                          <label>{dict.work.endSec}<input type="number" min={0} step={0.1} value={req.trim.end} onChange={e => setReq({ ...req, trim: { ...req.trim, end: Number(e.target.value) } })} /></label>
                          <span className="hint">{t(dict.work.trimHint, { time: fmtTime(playhead) })}</span>
                        </div>
                      )}
                      <div className="dim">{plan?.note ? tb(plan.note) : current?.name}</div>
                    </>
                  )}
                </div>
                <aside className="params">
                  <div className="pbody">
                    {page === 'transcode' && <TranscodeForm req={req} setReq={setReq} />}
                    {page === 'compress' && <CompressForm req={req} setReq={setReq} />}
                    {page === 'trim' && <TrimForm req={req} setReq={setReq} keyAt={keyAt} />}
                    {page === 'image' && <ImageForm req={req} setReq={setReq} />}
                    {page === 'merge' && <MergeForm req={req} setReq={setReq} />}
                    {page === 'audio' && <AudioForm req={req} setReq={setReq} />}
                    {page === 'subtitle' && <SubtitleForm req={req} setReq={setReq} files={files} />}
                    {page === 'picture' && <PictureForm req={req} setReq={setReq} />}
                    {page === 'advanced' && <AdvancedForm req={req} setReq={setReq} current={current} options={encOpts} query={optQuery} setQuery={setOptQuery} onlyChanged={onlyChanged} setOnlyChanged={setOnlyChanged} favorites={favorites} setFavorites={async names => { setFavorites(names); await AppService.SaveFavorites(names) }} />}
                    {page === 'filters' && <FilterForm req={req} setReq={setReq} query={filterQuery} setQuery={setFilterQuery} name={filterName} setName={setFilterName} hits={filterHits} />}
                    <PresetBar presets={presets.filter(p => p.task === page)} onApply={applyPreset} onSave={async () => {
                      const name = window.prompt(dict.form.presetName)
                      if (!name) return
                      try {
                        await AppService.SavePreset(name, { ...req, task: page, inputs: [] })
                        await refreshPresets()
                        say(dict.form.presetSaved)
                      } catch (e) { say(tb(errText(e))) }
                    }} onDelete={async id => { await AppService.DeletePreset(id); await refreshPresets() }} />
                  </div>
                  <div className="est">
                    <span className="dim">{dict.work.output}</span><span className="cut">{plan?.output ? plan.output.split(/[/\\]/).pop() : '—'}</span>
                    {plan?.estimateMB ? <><span className="dim">{dict.work.estimate}</span><span>{t(dict.work.aboutSize, { n: plan.estimateMB.toFixed(1) })}</span></> : null}
                  </div>
                </aside>
              </div>
              <footer className="cmd">
                <button className="btn bare" onClick={() => { setCmdOpen(v => !v); setCmdEdit(plan?.command || '') }}><Icon name="code" />{cmdOpen ? dict.work.hideCmd : dict.work.showCmd}</button>
                {cmdOpen && <>
                  <textarea className="area short" value={cmdEdit || plan?.command || ''} onChange={e => setCmdEdit(e.target.value)} />
                  <button className="btn" onClick={() => { navigator.clipboard.writeText(cmdEdit || plan?.command || ''); say(dict.work.copied) }}><Icon name="copy" />{dict.work.copy}</button>
                  <button className="btn" onClick={async () => {
                    try {
                      const next = await AppService.RequestFromCommand(cmdEdit || plan?.command || '')
                      setReq({ ...defaults(), ...next, inputs: files.map(f => f.path) })
                      setPage('advanced')
                      say(dict.work.reparsed)
                    } catch (e) { say(tb(errText(e))) }
                  }}><Icon name="refresh" />{dict.work.reparse}</button>
                </>}
                <span className="grow" />
                <button className="btn" disabled={!ready} onClick={() => start(false)}><Icon name="queue" />{dict.work.enqueue}</button>
                <button className="btn pri" disabled={!ready} onClick={() => start(true)}><Icon name="play" />{dict.work.startNow}</button>
              </footer>
            </>
          )}

          {page === 'info' && !current && (
            <div className="scroll">
              <DropZone title={dict.work.dropFile} hint={dict.info.dropHint} onPick={pick} />
            </div>
          )}

          {page === 'info' && current && (
            <div className="scroll">
              <div className="row" style={{ marginBottom: 12 }}>
                <button className="btn" onClick={() => setPage('home')}><Icon name="back" />{dict.info.back}</button>
                <span className="grow" />
                <select value={sel} onChange={e => setSel(Number(e.target.value))} style={{ width: 280 }}>
                  {files.map((f, i) => <option key={f.path} value={i}>{f.name}</option>)}
                </select>
              </div>
              {current.error ? <div className="banner">{tb(current.error)}</div> : null}
              <div className="row" style={{ gap: 14, marginBottom: 14 }}>
                <FileThumb src={fileThumbs[current.path]} kind={mediaIconName(current)} />
                <div className="grow">
                  <strong>{current.name}</strong>
                  <div className="dim">{current.format || dict.info.unknown} · {current.isImage ? dict.info.image : fmtTime(current.duration)} · {fmtSize(current.size)}</div>
                </div>
              </div>
              <div className="list">
                <div className="li"><span className="kind"><Icon name="file" /></span><span className="dim" style={{ width: 64 }}>{dict.info.file}</span><span className="grow cut">{current.path}</span></div>
                <div className="li"><span className="kind"><Icon name="info" /></span><span className="dim" style={{ width: 64 }}>{dict.info.format}</span><span>{current.format || '—'}</span></div>
                <div className="li"><span className="kind"><Icon name="clock" /></span><span className="dim" style={{ width: 64 }}>{dict.info.duration}</span><span className="num">{current.isImage ? dict.info.image : fmtTime(current.duration)}</span></div>
                <div className="li"><span className="kind"><Icon name="file" /></span><span className="dim" style={{ width: 64 }}>{dict.info.size}</span><span className="num">{fmtSize(current.size)}</span></div>
                <div className="li"><span className="kind"><Icon name="compress" /></span><span className="dim" style={{ width: 64 }}>{dict.info.bitrate}</span><span className="num">{current.bitRate ? `${Math.round(current.bitRate / 1000)} kbps` : '—'}</span></div>
                <div className="li"><span className="kind"><Icon name="picture" /></span><span className="dim" style={{ width: 64 }}>{dict.info.picture}</span><span>{current.width ? `${current.width}×${current.height}` : '—'}</span></div>
              </div>
              <h2>{dict.info.streams}</h2>
              <div className="list">
                {(current.streams || []).length === 0 && <div className="li dim">{dict.info.noStreams}</div>}
                {(current.streams || []).map(st => (
                  <div className="li" key={st.index}>
                    <span className="kind"><Icon name={st.type === 'video' ? 'film' : st.type === 'audio' ? 'audio' : st.type === 'subtitle' ? 'subtitle' : 'file'} /></span>
                    <span className="mono" style={{ width: 48 }}>0:{st.index}</span>
                    <strong style={{ width: 72, fontWeight: 500 }}>{st.type}</strong>
                    <span className="grow">{st.codec}{st.width ? ` · ${st.width}×${st.height}` : ''}{st.channels ? ` · ${t(dict.info.channels, { n: st.channels })}` : ''}{st.sampleRate ? ` · ${st.sampleRate} Hz` : ''}{st.language ? ` · ${st.language}` : ''}</span>
                  </div>
                ))}
              </div>
            </div>
          )}

          {page === 'import' && (
            <div className="scroll">
              <p className="dim row"><Icon name="code" />{dict.import.hint}</p>
              <textarea className="area" value={importText} onChange={e => setImportText(e.target.value)} placeholder={dict.import.placeholder} />
              {importPlan?.blocks?.length ? <div className="banner">{importPlan.blocks.map(tb).join('；')}</div> : null}
              {importPlan?.warnings?.length ? <div className="banner warn">{importPlan.warnings.map(tb).join('；')}</div> : null}
              {importPlan?.command && <><h2>{dict.import.willRun}</h2><div className="log mono">{importPlan.command}</div></>}
              <div className="row" style={{ marginTop: 14 }}>
                <button className="btn" disabled={!importText.trim()} onClick={async () => {
                  try {
                    const exported = await AppService.ExportImport(importText)
                    setImportText(exported)
                    say(dict.import.reexported)
                  } catch (e) { say(tb(errText(e))) }
                }}><Icon name="refresh" />{dict.import.reexport}</button>
                <button className="btn pri" disabled={!importPlan || !!importPlan.blocks?.length} onClick={async () => {
                  if (importPlan?.warnings?.length && !window.confirm(importPlan.warnings.map(tb).join('\n') + '\n' + dict.import.confirm)) return
                  try {
                    await AppService.EnqueueImport(importText)
                    await refreshJobs()
                    say(dict.work.queued)
                    setPage('queue')
                  } catch (e) { say(tb(errText(e))) }
                }}><Icon name="queue" />{dict.work.enqueue}</button>
              </div>
            </div>
          )}

          {page === 'record' && (
            <div className="scroll">
              <div className="sec" style={{ marginTop: 0 }}><Icon name="screen" /><h2>{dict.record.title}</h2></div>
              <div className="list">
                <div className="li"><span className="kind"><Icon name="screen" /></span><div className="grow">{dict.record.screen}</div>
                  <select style={{ width: 280 }} value={screen} onChange={e => setScreen(e.target.value)}>
                    {devices.filter(d => d.kind === 'screen' || d.kind === 'camera').map(d => <option key={d.id + d.name} value={d.id}>{d.name}</option>)}
                  </select>
                </div>
                <div className="li"><span className="kind"><Icon name="mic" /></span><div className="grow">{dict.record.mic}</div>
                  <select style={{ width: 280 }} value={mic} onChange={e => setMic(e.target.value)}>
                    <option value="">{dict.record.noAudio}</option>
                    {devices.filter(d => d.kind === 'mic').map(d => <option key={d.id + d.name} value={d.id}>{d.name}</option>)}
                  </select>
                </div>
              </div>
              <p className="hint">{dict.record.hint}</p>
              <div className="row" style={{ marginTop: 12 }}>
                {!live && <button className="btn pri" disabled={!screen} onClick={async () => {
                  try { await AppService.StartRecord(screen, mic, 30); setLive(true); setLiveNote(dict.record.recording); say(dict.record.started) } catch (e) { say(tb(errText(e))) }
                }}><Icon name="record" />{dict.record.start}</button>}
                {live && <button className="btn" onClick={async () => {
                  try {
                    const path = await AppService.StopRecord()
                    setLive(false)
                    setLiveNote(path ? t(dict.record.saved, { path }) : dict.record.stopped)
                    say(dict.record.recordStopped)
                  } catch (e) { say(tb(errText(e))) }
                }}><Icon name="stop" />{dict.record.stop}</button>}
              </div>
              <div className="sec"><Icon name="stream" /><h2>{dict.record.stream}</h2></div>
              <div className="f"><label>{dict.record.file}</label>
                <div className="row">
                  <select value={current?.path || ''} onChange={e => {
                    const i = files.findIndex(f => f.path === e.target.value)
                    if (i >= 0) setSel(i)
                  }}>
                    {!files.length && <option value="">{dict.work.noFiles}</option>}
                    {files.map(f => <option key={f.path} value={f.path}>{f.name}</option>)}
                  </select>
                  <button className="btn" onClick={pick}><Icon name="plus" />{dict.record.pick}</button>
                </div>
              </div>
              <div className="f"><label>{dict.record.url}</label><input type="text" value={streamURL} onChange={e => setStreamURL(e.target.value)} placeholder="rtmp://..." /></div>
              <p className="hint">{dict.record.streamHint}</p>
              <div className="row">
                {!live && <button className="btn" disabled={!current || !streamURL.trim()} onClick={async () => {
                  try { await AppService.StartStream(current!.path, streamURL); setLive(true); setLiveNote(dict.record.streaming); say(dict.record.streamStarted) } catch (e) { say(tb(errText(e))) }
                }}><Icon name="stream" />{dict.record.startStream}</button>}
                {live && <button className="btn" onClick={async () => {
                  try { await AppService.StopStream(); setLive(false); setLiveNote(dict.record.streamStopped); say(dict.record.streamStopped) } catch (e) { say(tb(errText(e))) }
                }}><Icon name="stop" />{dict.record.stopStream}</button>}
              </div>
              {liveNote && <p className="dim" style={{ marginTop: 12 }}>{liveNote}</p>}
            </div>
          )}

          {page === 'queue' && (
            <div className="scroll">
              <div className="row" style={{ marginBottom: 12 }}>
                <span className="grow" />
                <button className="btn" onClick={() => AppService.ClearFinished().then(refreshJobs).catch(e => say(tb(errText(e))))}><Icon name="check" />{dict.queue.clearDone}</button>
                <button className="btn" onClick={() => AppService.ClearHistory().then(() => { refreshJobs(); setRecent([]) }).catch(e => say(tb(errText(e))))}><Icon name="trash" />{dict.queue.clearHistory}</button>
              </div>
              {log && <div ref={logBox} style={{ marginBottom: 12 }}><h2>{dict.queue.log}</h2><div className="log mono">{log}</div></div>}
              <div className="list">
                {jobs.length === 0 && <div className="empty-list"><Icon name="queue" size={28} /><span>{dict.queue.empty}</span></div>}
                {jobs.map(j => (
                  <div className="q" key={j.id}>
                    <span className={`qico ${statusTone(j.status)}`}><Icon name={statusIcon(j.status)} /></span>
                    <div className="qmain">
                      <div className="cut"><strong style={{ fontWeight: 500 }}>{baseName(j.output) || tb(j.title)}</strong><span className={`chip ${statusTone(j.status)}`}>{statusText(j.status, dict)}</span></div>
                      <div className="faint cut">{tb(j.title)}{j.output ? ` · ${j.output}` : ''}</div>
                      {j.status === 'running' || j.status === 'paused' ? <div className="pbar"><i style={{ width: `${Math.round(j.progress * 100)}%` }} /></div> : null}
                      {j.status === 'failed' && j.error ? <div className="cut" style={{ color: 'var(--bad)' }}>{tb(j.error)}</div> : null}
                      {j.status === 'done' && j.outputMissing ? <div className="cut" style={{ color: 'var(--bad)' }}>{dict.queue.missing}</div> : null}
                    </div>
                    <div className="qside">
                      <div className="qmeta">
                        <span className="num">{t(dict.queue.elapsed, { time: fmtElapsed(jobElapsed(j, now)) })}</span>
                        {(j.status === 'running' || j.status === 'paused') && j.progress > 0 ? <span className="num">{Math.round(j.progress * 100)}%</span> : null}
                        {j.speed ? <span className="num">{j.speed}</span> : null}
                      </div>
                      <div className="row qacts">
                        {j.status === 'running' && <button className="btn bare icon" title={dict.queue.pause} aria-label={dict.queue.pause} onClick={() => AppService.Pause(j.id).catch(e => say(tb(errText(e))))}><Icon name="pause" /></button>}
                        {j.status === 'paused' && <button className="btn bare icon" title={dict.queue.resume} aria-label={dict.queue.resume} onClick={() => AppService.Resume(j.id).catch(e => say(tb(errText(e))))}><Icon name="play" /></button>}
                        {(j.status === 'running' || j.status === 'paused' || j.status === 'waiting') && <button className="btn bare icon" title={dict.queue.cancel} aria-label={dict.queue.cancel} onClick={() => AppService.Cancel(j.id).then(refreshJobs).catch(e => say(tb(errText(e))))}><Icon name="x" /></button>}
                        {(j.status === 'failed' || j.status === 'canceled' || j.status === 'interrupted') && <button className="btn bare icon" title={dict.queue.retry} aria-label={dict.queue.retry} onClick={() => AppService.Retry(j.id).then(refreshJobs).catch(e => say(tb(errText(e))))}><Icon name="retry" /></button>}
                        {j.status === 'done' && <button className="btn bare icon" title={dict.queue.reveal} aria-label={dict.queue.reveal} onClick={() => AppService.Reveal(j.output).then(() => say(dict.queue.revealed)).catch(e => { say(tb(errText(e))); refreshJobs() })}><Icon name="folder" /></button>}
                        {j.status === 'done' && <button className="btn bare icon" title={dict.queue.open} aria-label={dict.queue.open} onClick={() => AppService.OpenPath(j.output).then(() => say(dict.queue.opened)).catch(e => { say(tb(errText(e))); refreshJobs() })}><Icon name="open" /></button>}
                        <button className="btn bare icon" title={dict.queue.log} aria-label={dict.queue.log} onClick={() => AppService.ReadLog(j.logPath).then(text => {
                          if (!text) { say(dict.queue.noLog); setLog(''); return }
                          setLog(text)
                          say(dict.queue.logOpened)
                        }).catch(e => say(tb(errText(e))))}><Icon name="log" /></button>
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          )}

          {page === 'settings' && (
            <div className="scroll">
              <div className="sec" style={{ marginTop: 0 }}><Icon name="sliders" /><h2>{dict.settings.appearance}</h2></div>
              <div className="list">
                <div className="li">
                  <span className="kind"><Icon name="info" /></span>
                  <div className="grow">{dict.settings.language}<div className="faint">{dict.settings.languageHint}</div></div>
                  <select style={{ width: 180 }} value={settings.language || 'system'} onChange={async e => {
                    const language = e.target.value
                    const next = { ...settings, language }
                    setSettings(next)
                    setPref(language === 'system' ? 'system' : language as typeof pref)
                    try { await AppService.SaveSettings(next) } catch (err) { say(tb(errText(err))) }
                  }}>
                    <option value="system">{dict.settings.followSystem}</option>
                    {LOCALES.map(item => <option key={item.code} value={item.code}>{item.label}</option>)}
                  </select>
                </div>
                <div className="li">
                  <span className="kind"><Icon name="picture" /></span>
                  <div className="grow">{dict.settings.theme}</div>
                  <select style={{ width: 180 }} value={settings.theme || 'system'} onChange={async e => {
                    const theme = normalizeTheme(e.target.value)
                    const next = { ...settings, theme }
                    setSettings(next)
                    const resolved = applyTheme(theme)
                    void AppService.SetWindowTheme(resolved).catch(() => {})
                    try { await AppService.SaveSettings(next) } catch (err) { say(tb(errText(err))) }
                  }}>
                    <option value="light">{dict.settings.themeLight}</option>
                    <option value="dark">{dict.settings.themeDark}</option>
                    <option value="system">{dict.settings.themeSystem}</option>
                  </select>
                </div>
              </div>
              <div className="sec"><Icon name="sliders" /><h2>{dict.settings.ffmpeg}</h2></div>
              <div className="list">
                <div className="li"><span className="kind"><Icon name="info" /></span><div className="grow">{dict.settings.version}<div className="faint">{status?.version || tb(status?.error || '') || dict.settings.notReady}</div></div></div>
                <div className="li"><span className="kind"><Icon name="folder" /></span><div className="grow">{dict.settings.source}<div className="faint">{status?.ffmpeg || dict.settings.notFound}</div></div><span className="dim">{status?.source}</span></div>
                <div className="li">
                  <span className="kind"><Icon name="folder" /></span>
                  <div className="grow">{dict.settings.customDir}<div className="faint">{dict.settings.customHint}</div></div>
                  <button className="btn" onClick={async () => {
                    const dir = await AppService.PickFFmpeg()
                    if (dir) setSettings({ ...settings, ffmpegPath: dir })
                  }}><Icon name="folder" />{dict.settings.choose}</button>
                </div>
                <div className="li">
                  <span className="kind"><Icon name="queue" /></span>
                  <div className="grow">{dict.settings.concurrency}</div>
                  <select style={{ width: 90 }} value={settings.concurrency} onChange={e => setSettings({ ...settings, concurrency: Number(e.target.value) })}>
                    {[1, 2, 3, 4].map(n => <option key={n} value={n}>{n}</option>)}
                  </select>
                </div>
              </div>
              <div className="row" style={{ marginTop: 14 }}>
                <button className="btn pri" onClick={async () => {
                  try { setStatus(await AppService.SaveSettings(settings)); say(dict.settings.saved) } catch (e) { say(tb(errText(e))) }
                }}><Icon name="save" />{dict.settings.save}</button>
                <button className="btn" onClick={async () => { setStatus(await AppService.Rescan()); say(dict.settings.rescanned) }}><Icon name="refresh" />{dict.settings.rescan}</button>
              </div>
              <div className="sec"><Icon name="compress" /><h2>{dict.settings.hardware}</h2></div>
              <div className="list">
                {(status?.hardware || []).length === 0 && <div className="li dim">{dict.settings.noHardware}</div>}
                {(status?.hardware || []).map(h => (
                  <div className="li" key={h.name}><span className="kind"><Icon name={h.ok ? 'check' : 'x'} /></span><span className="grow mono">{h.name}</span><span style={{ color: h.ok ? 'var(--ok)' : 'var(--bad)' }}>{h.ok ? dict.settings.available : dict.settings.unavailable}</span></div>
                ))}
              </div>
              <div className="sec"><Icon name="info" /><h2>{dict.settings.about}</h2></div>
              <div className="list">
                <div className="li about-row">
                  <img className="about-ico" src={appIcon} alt="" />
                  <div className="grow">
                    Travisher
                    <div className="faint">{t(dict.about.version, { version: appVersion })} · MIT</div>
                    <div className="faint">{dict.about.body}</div>
                    <div className="faint">{status?.version ? t(dict.about.ffmpegVersion, { version: ffmpegLabel(status.version) }) : dict.about.ffmpegMissing}</div>
                    <button className="btn bare about-link" onClick={() => AppService.OpenRepo().catch(e => say(tb(errText(e))))}>{repoHost}</button>
                  </div>
                  <button className="btn" onClick={() => setAboutOpen(true)}><Icon name="info" />{dict.about.open}</button>
                  <button className="btn" onClick={async () => {
                    try { setUpdateNote(await AppService.CheckUpdate()) } catch (e) { say(tb(errText(e))) }
                  }}><Icon name="refresh" />{dict.settings.checkUpdate}</button>
                </div>
              </div>
              {updateNote && <p className="hint">{updateNote}</p>}
            </div>
          )}
        </div>
      </section>
      {toast && <div className="toast" role="status">{toast}</div>}
      {askClose && (
        <div className="modal">
          <div className="dialog">
            <span className="dico"><Icon name="queue" /></span>
            <strong>{dict.close.title}</strong>
            <p className="dim">{dict.close.body}</p>
            <div className="row">
              <button className="btn" onClick={() => { setAskClose(false); AppService.ConfirmClose(false) }}><Icon name="play" />{dict.close.background}</button>
              <button className="btn pri" onClick={() => { setAskClose(false); AppService.ConfirmClose(true) }}><Icon name="stop" />{dict.close.stop}</button>
            </div>
          </div>
        </div>
      )}
      {aboutOpen && (
        <div className="modal" onClick={() => setAboutOpen(false)}>
          <div className="dialog about" role="dialog" aria-modal="true" aria-labelledby="about-title" onClick={e => e.stopPropagation()}>
            <img className="about-mark" src={appIcon} alt="" />
            <strong id="about-title">Travisher</strong>
            <p className="dim">{dict.about.tagline}</p>
            <p>{t(dict.about.version, { version: appVersion })}</p>
            <p className="dim">{dict.about.body}</p>
            <div className="about-meta">
              <p>{dict.about.license}</p>
              <p>{dict.about.ffmpeg}</p>
              <p className="mono">{status?.version ? t(dict.about.ffmpegVersion, { version: ffmpegLabel(status.version) }) : dict.about.ffmpegMissing}</p>
              <p>
                {dict.about.repo}{' '}
                <button className="btn bare about-link" onClick={() => AppService.OpenRepo().catch(e => say(tb(errText(e))))}>{repoHost}</button>
              </p>
              <p className="faint">{dict.about.copyright}</p>
            </div>
            <button ref={aboutClose} className="btn pri" onClick={() => setAboutOpen(false)}>{dict.about.close}</button>
          </div>
        </div>
      )}
      {usageOpen && (
        <div className="modal" onClick={() => setUsageOpen(false)}>
          <div className="dialog usage" role="dialog" aria-modal="true" aria-labelledby="usage-title" onClick={e => e.stopPropagation()}>
            <strong id="usage-title">{dict.usage.title}</strong>
            <p className="dim">{dict.usage.body}</p>
            <ol>
              <li>{dict.usage.step1}</li>
              <li>{dict.usage.step2}</li>
              <li>{dict.usage.step3}</li>
            </ol>
            <button ref={usageClose} className="btn pri" onClick={() => setUsageOpen(false)}>{dict.usage.close}</button>
          </div>
        </div>
      )}
    </div>
  )
}

function TranscodeForm({ req, setReq }: { req: Request, setReq: (r: Request) => void }) {
  const { dict } = useI18n()
  const t = req.transcode
  const set = (patch: Partial<typeof t>) => setReq({ ...req, transcode: { ...t, ...patch } })
  return <>
    <div className="f"><label>{dict.form.format}</label><select value={t.format} onChange={e => set({ format: e.target.value })}>{['mp4', 'mkv', 'mov', 'webm'].map(x => <option key={x}>{x}</option>)}</select></div>
    <div className="f"><label>{dict.form.video}</label><select value={t.video} onChange={e => set({ video: e.target.value })}>
      <option value="copy">{dict.form.copyVideo}</option><option value="h264">H.264</option><option value="h265">H.265</option><option value="av1">AV1</option>
    </select></div>
    {t.video !== 'copy' && <div className="f"><label className="lab"><span>{dict.form.quality}</span><b>CRF {t.crf}</b></label><input type="range" min={14} max={36} value={t.crf} onChange={e => set({ crf: Number(e.target.value) })} /><span className="hint">{dict.form.crfHint}</span></div>}
    {t.video !== 'copy' && <div className="f"><label>{dict.form.resolution}</label><select value={t.resolution} onChange={e => set({ resolution: e.target.value })}>
      <option value="source">{dict.form.keep}</option><option value="2160">2160p</option><option value="1080">1080p</option><option value="720">720p</option>
    </select></div>}
    {(t.video === 'h264' || t.video === 'h265') && <label className="f tog"><span>{dict.form.hardware}<small className="hint">{dict.form.hardwareHint}</small></span><input className="sw" type="checkbox" checked={t.hardware} onChange={e => set({ hardware: e.target.checked })} /></label>}
    <div className="f"><label>{dict.form.audio}</label><select value={t.audio} onChange={e => set({ audio: e.target.value })}><option value="aac">AAC</option><option value="opus">Opus</option><option value="copy">{dict.form.keep}</option></select></div>
  </>
}

function CompressForm({ req, setReq }: { req: Request, setReq: (r: Request) => void }) {
  const { dict } = useI18n()
  const c = req.compress
  const set = (patch: Partial<typeof c>) => setReq({ ...req, compress: { ...c, ...patch } })
  return <>
    <div className="f"><div className="lab">{dict.form.compressMode}</div><div className="seg">{[['quality', dict.form.byQuality], ['size', dict.form.targetSize], ['bitrate', dict.form.byBitrate]].map(([v, n]) => <button key={v} className={c.mode === v ? 'on' : ''} onClick={() => set({ mode: v })}>{n}</button>)}</div></div>
    {c.mode === 'size' && <div className="f"><label className="lab"><span>{dict.form.targetSize}</span><b>{c.targetMB} MB</b></label><input type="range" min={1} max={500} value={c.targetMB} onChange={e => set({ targetMB: Number(e.target.value) })} /><span className="hint">{dict.form.twoPass}</span></div>}
    {c.mode === 'quality' && <div className="f"><label className="lab"><span>{dict.form.quality}</span><b>CRF {c.crf}</b></label><input type="range" min={18} max={36} value={c.crf} onChange={e => set({ crf: Number(e.target.value) })} /></div>}
    {c.mode === 'bitrate' && <div className="f"><label className="lab"><span>{dict.form.videoBitrate}</span><b>{c.bitrateK} kbps</b></label><input type="range" min={300} max={12000} step={100} value={c.bitrateK} onChange={e => set({ bitrateK: Number(e.target.value) })} /></div>}
    <div className="f"><label>{dict.form.encoder}</label><select value={c.video} onChange={e => set({ video: e.target.value })}><option value="h264">H.264</option><option value="h265">H.265</option></select></div>
    <div className="f"><label>{dict.form.speed}</label><select value={c.speed} onChange={e => set({ speed: e.target.value })}><option value="fast">{dict.form.faster}</option><option value="medium">{dict.form.medium}</option><option value="slow">{dict.form.slower}</option></select></div>
    <div className="f"><label>{dict.form.resolution}</label><select value={c.resolution} onChange={e => set({ resolution: e.target.value })}><option value="source">{dict.form.keep}</option><option value="1080">1080p</option><option value="720">720p</option></select></div>
  </>
}

function TrimForm({ req, setReq, keyAt }: { req: Request, setReq: (r: Request) => void, keyAt: number | null }) {
  const { dict, t } = useI18n()
  const trim = req.trim
  const set = (patch: Partial<typeof trim>) => setReq({ ...req, trim: { ...trim, ...patch } })
  return <>
    <label className="f tog"><span>{dict.form.lossless}<small className="hint">{dict.form.losslessHint}</small></span><input className="sw" type="checkbox" checked={trim.lossless} onChange={e => set({ lossless: e.target.checked })} /></label>
    {trim.lossless && keyAt != null && <p className="hint">{t(dict.form.keyframe, { time: fmtTime(keyAt) })}</p>}
    <div className="f"><label>{dict.form.format}</label><select value={trim.format} onChange={e => set({ format: e.target.value })}><option value="same">{dict.form.sameFormat}</option><option value="mp4">mp4</option><option value="mkv">mkv</option></select></div>
  </>
}

function ImageForm({ req, setReq }: { req: Request, setReq: (r: Request) => void }) {
  const { dict, t } = useI18n()
  const im = req.image
  const set = (patch: Partial<typeof im>) => setReq({ ...req, image: { ...im, ...patch } })
  return <>
    <div className="f"><div className="lab">{dict.form.action}</div><div className="seg">{[['convert', dict.form.convert], ['video', dict.form.toVideo], ['gif', dict.form.gif]].map(([v, n]) => <button key={v} className={im.mode === v ? 'on' : ''} onClick={() => set({ mode: v })}>{n}</button>)}</div></div>
    {im.mode === 'convert' && <div className="f"><label>{dict.form.format}</label><select value={im.format} onChange={e => set({ format: e.target.value })}>{['jpg', 'png', 'webp', 'bmp', 'tiff'].map(x => <option key={x}>{x}</option>)}</select></div>}
    {im.mode === 'convert' && (im.format === 'jpg' || im.format === 'webp') && <div className="f"><label className="lab"><span>{dict.form.imageQuality}</span><b>{im.quality}</b></label><input type="range" min={40} max={100} value={im.quality} onChange={e => set({ quality: Number(e.target.value) })} /></div>}
    {im.mode === 'video' && <div className="f"><label className="lab"><span>{dict.form.duration}</span><b>{t(dict.form.seconds, { n: im.seconds })}</b></label><input type="range" min={1} max={30} value={im.seconds} onChange={e => set({ seconds: Number(e.target.value) })} /></div>}
    {im.mode === 'video' && <div className="f"><label>{dict.form.fps}</label><select value={im.fps} onChange={e => set({ fps: Number(e.target.value) })}><option value={24}>24</option><option value={30}>30</option><option value={60}>60</option></select></div>}
    {im.mode === 'gif' && <div className="f"><label>{dict.form.width}</label><select value={im.gifWidth} onChange={e => set({ gifWidth: Number(e.target.value) })}><option value={320}>320</option><option value={480}>480</option><option value={640}>640</option></select></div>}
    {im.mode === 'gif' && <div className="f"><label>{dict.form.fps}</label><select value={im.gifFps} onChange={e => set({ gifFps: Number(e.target.value) })}><option value={8}>8</option><option value={12}>12</option><option value={15}>15</option></select><span className="hint">{dict.form.gifHint}</span></div>}
  </>
}

function MergeForm({ req, setReq }: { req: Request, setReq: (r: Request) => void }) {
  const { dict } = useI18n()
  const m = req.merge
  return <div className="f"><label>{dict.form.mergeMode}</label><select value={m.mode} onChange={e => setReq({ ...req, merge: { mode: e.target.value } })}>
    <option value="auto">{dict.form.mergeAuto}</option>
    <option value="copy">{dict.form.mergeCopy}</option>
    <option value="encode">{dict.form.mergeEncode}</option>
  </select><span className="hint">{dict.form.mergeHint}</span></div>
}

function AudioForm({ req, setReq }: { req: Request, setReq: (r: Request) => void }) {
  const { dict } = useI18n()
  const a = req.audio
  const set = (patch: Partial<typeof a>) => setReq({ ...req, audio: { ...a, ...patch } })
  return <>
    <div className="f"><div className="lab">{dict.form.action}</div><div className="seg">{[['extract', dict.form.extract], ['convert', dict.form.convertAudio], ['loudnorm', dict.form.loudness]].map(([v, n]) => <button key={v} className={a.mode === v ? 'on' : ''} onClick={() => set({ mode: v })}>{n}</button>)}</div></div>
    <div className="f"><label>{dict.form.format}</label><select value={a.format} onChange={e => set({ format: e.target.value })}>{['m4a', 'mp3', 'wav', 'flac', 'opus'].map(x => <option key={x}>{x}</option>)}</select></div>
    {a.mode === 'extract' && <span className="hint">{dict.form.extractHint}</span>}
    {a.mode === 'loudnorm' && <span className="hint">{dict.form.loudHint}</span>}
  </>
}

function SubtitleForm({ req, setReq, files }: { req: Request, setReq: (r: Request) => void, files: Media[] }) {
  const { dict } = useI18n()
  const s = req.subtitle
  const set = (patch: Partial<typeof s>) => setReq({ ...req, subtitle: { ...s, ...patch } })
  const subs = files.filter(f => f.hasSubtitle && !f.hasVideo)
  return <>
    <div className="f"><div className="lab">{dict.form.action}</div><div className="seg">{[['embed', dict.form.embed], ['burn', dict.form.burn]].map(([v, n]) => <button key={v} className={s.mode === v ? 'on' : ''} onClick={() => set({ mode: v })}>{n}</button>)}</div></div>
    <div className="f"><label>{dict.form.subtitleFile}</label><select value={s.path} onChange={e => set({ path: e.target.value })}>
      <option value="">{dict.form.autoSub}</option>
      {subs.map(f => <option key={f.path} value={f.path}>{f.name}</option>)}
    </select><span className="hint">{dict.form.subHint}</span></div>
    {s.mode === 'embed' && <div className="f"><label>{dict.form.format}</label><select value={s.format} onChange={e => set({ format: e.target.value })}><option value="mp4">mp4</option><option value="mkv">mkv</option></select></div>}
  </>
}

function PictureForm({ req, setReq }: { req: Request, setReq: (r: Request) => void }) {
  const { dict } = useI18n()
  const p = req.picture
  const set = (patch: Partial<typeof p>) => setReq({ ...req, picture: { ...p, ...patch } })
  return <>
    <div className="f"><label>{dict.form.rotate}</label><select value={p.rotate} onChange={e => set({ rotate: e.target.value })}>
      <option value="auto">{dict.form.rotateAuto}</option><option value="0">{dict.form.rotateNone}</option><option value="90">{dict.form.rotate90}</option><option value="180">{dict.form.rotate180}</option><option value="270">{dict.form.rotate270}</option>
    </select></div>
    <div className="f"><label>{dict.form.scale}</label><select value={p.scale} onChange={e => set({ scale: e.target.value })}><option value="source">{dict.form.keep}</option><option value="1080">1080p</option><option value="720">720p</option></select></div>
    <div className="f"><label>{dict.form.cropW}</label><input type="number" min={0} value={p.cropW} onChange={e => set({ cropW: Number(e.target.value) })} /></div>
    <div className="f"><label>{dict.form.cropH}</label><input type="number" min={0} value={p.cropH} onChange={e => set({ cropH: Number(e.target.value) })} /><span className="hint">{dict.form.cropHint}</span></div>
    <label className="f tog"><span>{dict.form.deshake}<small className="hint">{dict.form.deshakeHint}</small></span><input className="sw" type="checkbox" checked={!!p.deshake} onChange={e => set({ deshake: e.target.checked })} /></label>
  </>
}

function AdvancedForm({ req, setReq, current, options, query, setQuery, onlyChanged, setOnlyChanged, favorites, setFavorites }: {
  req: Request, setReq: (r: Request) => void, current?: Media, options: Option[], query: string, setQuery: (v: string) => void,
  onlyChanged: boolean, setOnlyChanged: (v: boolean) => void, favorites: string[], setFavorites: (v: string[]) => void
}) {
  const { dict } = useI18n()
  const a = req.advanced || { maps: [], video: 'copy', audio: 'copy', vf: '', af: '', params: {}, format: 'mp4', filters: [] }
  const set = (patch: Partial<typeof a>) => setReq({ ...req, custom: true, advanced: { ...a, ...patch } })
  const maps = (a.maps && a.maps.length ? a.maps : (current?.streams || []).filter(st => st.type === 'video' || st.type === 'audio' || st.type === 'subtitle').map(st => `0:${st.index}`)).join(' ')
  const params = a.params || {}
  const shown = options.filter(o => {
    const hit = !query || o.name.includes(query) || (o.help || '').toLowerCase().includes(query.toLowerCase())
    const changed = params[o.name] != null && params[o.name] !== ''
    const fav = favorites.includes(o.name)
    return hit && (!onlyChanged || changed) && (query || onlyChanged || fav || options.indexOf(o) < 12 || changed)
  })
  return <>
    <div className="f"><label>{dict.form.format}</label><select value={a.format} onChange={e => set({ format: e.target.value })}>{['mp4', 'mkv', 'mov', 'webm'].map(x => <option key={x}>{x}</option>)}</select></div>
    <div className="f"><label>{dict.form.map}</label><input type="text" value={maps} onChange={e => set({ maps: e.target.value.split(/\s+/).filter(Boolean) })} /><span className="hint">{dict.form.mapHint}</span></div>
    <div className="f"><label>{dict.form.videoEnc}</label><input type="text" value={a.video} onChange={e => set({ video: e.target.value })} /><span className="hint">{dict.form.videoEncHint}</span></div>
    <div className="f"><label>{dict.form.audioEnc}</label><input type="text" value={a.audio} onChange={e => set({ audio: e.target.value })} /></div>
    <div className="f"><label>{dict.form.vf}</label><input type="text" value={a.vf} onChange={e => set({ vf: e.target.value })} /></div>
    <div className="f"><label>{dict.form.af}</label><input type="text" value={a.af} onChange={e => set({ af: e.target.value })} /></div>
    <div className="f"><label>{dict.form.searchOpt}</label><input type="text" value={query} onChange={e => setQuery(e.target.value)} placeholder="crf, preset" /></div>
    <label className="f tog"><span>{dict.form.onlyChanged}</span><input className="sw" type="checkbox" checked={onlyChanged} onChange={e => setOnlyChanged(e.target.checked)} /></label>
    {shown.map(o => <OptionField key={o.name} option={o} value={params[o.name] ?? ''} favorite={favorites.includes(o.name)} onFavorite={() => setFavorites(favorites.includes(o.name) ? favorites.filter(x => x !== o.name) : [...favorites, o.name])} onChange={v => {
      const next = { ...params }
      if (v === '' || v === (o.default || '')) delete next[o.name]
      else next[o.name] = v
      set({ params: next })
    }} />)}
  </>
}

function OptionField({ option, value, favorite, onFavorite, onChange }: { option: Option, value: string, favorite: boolean, onFavorite: () => void, onChange: (v: string) => void }) {
  const { dict } = useI18n()
  const helpMap: Record<string, string> = { crf: dict.form.helpCrf, preset: dict.form.helpPreset, b: dict.form.helpBitrate, g: dict.form.helpGop, bf: dict.form.helpBf }
  const help = helpMap[option.name] || option.help
  const type = (option.type || '').toLowerCase()
  return <div className="f">
    <label className="lab"><span>{option.name}{favorite ? ' ★' : ''}</span><button className="btn bare" onClick={onFavorite}><Icon name="star" />{favorite ? dict.form.unfavorite : dict.form.favorite}</button></label>
    {option.values && option.values.length > 0 ? (
      <select value={value} onChange={e => onChange(e.target.value)}>
        <option value="">{dict.form.auto}</option>
        {option.values.map(v => <option key={v.name} value={v.name}>{v.name}</option>)}
      </select>
    ) : type === 'boolean' ? (
      <select value={value} onChange={e => onChange(e.target.value)}><option value="">{dict.form.auto}</option><option value="1">{dict.form.on}</option><option value="0">{dict.form.off}</option></select>
    ) : type.includes('int') || type === 'float' || type === 'double' ? (
      <>
        <input type="number" value={value} onChange={e => onChange(e.target.value)} />
        {option.min && option.max && Number(option.max) - Number(option.min) <= 1000 && Number(option.max) > Number(option.min) ? <input type="range" min={Number(option.min)} max={Number(option.max)} value={value || option.default || option.min} onChange={e => onChange(e.target.value)} /> : null}
      </>
    ) : (
      <input type="text" value={value} onChange={e => onChange(e.target.value)} placeholder={option.default || ''} />
    )}
    {help ? <span className="hint">{help}</span> : null}
  </div>
}

function FilterForm({ req, setReq, query, setQuery, name, setName, hits }: { req: Request, setReq: (r: Request) => void, query: string, setQuery: (v: string) => void, name: string, setName: (v: string) => void, hits: { name: string, help: string }[] }) {
  const { dict, t } = useI18n()
  const a = req.advanced || { maps: [], video: 'copy', audio: 'copy', vf: '', af: '', params: {}, format: 'mp4', filters: [] }
  const steps = (a.filters || []) as FilterStep[]
  const apply = async (next: FilterStep[]) => {
    const vf = await AppService.BuildFilter(next)
    setReq({ ...req, advanced: { ...a, filters: next, vf } })
  }
  return <>
    <div className="f"><label>{dict.form.searchFilter}</label><input type="text" value={query} onChange={e => setQuery(e.target.value)} placeholder="scale, crop, fps" /></div>
    <div className="f"><label>{dict.form.filterName}</label><input type="text" value={name} onChange={e => setName(e.target.value)} list="filter-hits" />
      <datalist id="filter-hits">{hits.map(h => <option key={h.name} value={h.name}>{h.help}</option>)}</datalist>
    </div>
    <button className="btn" onClick={() => apply([...steps, { name, params: {} }])}><Icon name="plus" />{dict.form.addFilter}</button>
    <GraphEditor req={req} setReq={setReq} name={name} />
    <div className="list" style={{ marginTop: 10 }}>
      {steps.length === 0 && <div className="li dim">{dict.form.noFilter}</div>}
      {steps.map((st, i) => (
        <div className="li" key={i}>
          <span className="grow mono">{st.name}{Object.keys(st.params || {}).length ? '=' + Object.entries(st.params).map(([k, v]) => `${k}=${v}`).join(':') : ''}</span>
          <button className="btn bare" onClick={() => apply(steps.filter((_, j) => j !== i))}><Icon name="trash" />{dict.form.delete}</button>
        </div>
      ))}
    </div>
    {steps.length > 0 && <div className="f"><label>{dict.form.params}</label><input type="text" placeholder="w=1280:h=-2" onBlur={e => {
      const raw = e.target.value.trim()
      if (!raw) return
      const params: Record<string, string> = {}
      for (const part of raw.split(':')) {
        const i = part.indexOf('=')
        if (i > 0) params[part.slice(0, i)] = part.slice(i + 1)
      }
      const next = steps.map((st, i) => i === steps.length - 1 ? { ...st, params } : st)
      apply(next)
      e.target.value = ''
    }} /><span className="hint">{t(dict.form.filterHint, { chain: a.vf || dict.form.empty })}</span></div>}
  </>
}

function GraphEditor({ req, setReq, name }: { req: Request, setReq: (r: Request) => void, name: string }) {
  const { dict } = useI18n()
  const g: FilterGraph = req.graph || { nodes: [], edges: [] }
  const nodes = g.nodes || []
  const edges = g.edges || []
  const save = (next: FilterGraph) => setReq({ ...req, graph: next, custom: true })
  return <div className="f">
    <label>{dict.form.graph}</label>
    <button className="btn" onClick={() => {
      const id = 'n' + (nodes.length + 1)
      const node: GraphNode = { id, name: name || 'scale', params: {}, x: 20, y: 20 + nodes.length * 36 }
      const nextEdges: GraphEdge[] = nodes.length ? [...edges, { from: nodes[nodes.length - 1].id, to: id }] : edges
      save({ nodes: [...nodes, node], edges: nextEdges })
    }}><Icon name="plus" />{dict.form.addNode}</button>
    <div className="graph">
      {nodes.map(n => <div key={n.id} className="gnode">{n.id} · {n.name}</div>)}
      {edges.map((e, i) => <div key={i} className="faint">{e.from} → {e.to}</div>)}
    </div>
    {nodes.length > 1 && <div className="row">
      <button className="btn" onClick={() => {
        const last = nodes[nodes.length - 1]
        const prev = nodes[nodes.length - 2]
        save({ nodes, edges: [...edges, { from: prev.id, to: last.id }] })
      }}><Icon name="merge" />{dict.form.connect}</button>
    </div>}
  </div>
}

function PresetBar({ presets, onApply, onSave, onDelete }: { presets: Preset[], onApply: (id: string) => void, onSave: () => void, onDelete: (id: string) => void }) {
  const { dict, t } = useI18n()
  return <div className="f">
    <label>{dict.form.preset}</label>
    <select defaultValue="" onChange={e => { if (e.target.value) onApply(e.target.value); e.target.value = '' }}>
      <option value="">{dict.form.applyPreset}</option>
      {presets.map(p => <option key={p.id} value={p.id}>{presetLabel(p, dict)}</option>)}
    </select>
    <div className="row" style={{ marginTop: 8 }}>
      <button className="btn" onClick={onSave}><Icon name="save" />{dict.form.savePreset}</button>
      {presets.filter(p => !p.builtin).map(p => <button key={p.id} className="btn bare" onClick={() => onDelete(p.id)}><Icon name="trash" />{t(dict.form.deletePreset, { name: p.name })}</button>)}
    </div>
  </div>
}
