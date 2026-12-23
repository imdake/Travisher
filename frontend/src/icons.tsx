import type { Media } from '../bindings/github.com/imdake/travisher/internal/ffrun/models'

const P = {
  home: 'M3 8l7-5 7 5v8H3zM8 16v-5h4v5',
  transcode: 'M4 7h11l-3-3M16 13H5l3 3',
  compress: 'M10 3v5M7.5 5.5L10 8l2.5-2.5M10 17v-5M7.5 14.5L10 12l2.5 2.5M4 10h12',
  trim: 'M6 4l8 9M14 4l-8 9M5 13a2 2 0 100 4 2 2 0 000-4M15 13a2 2 0 100 4 2 2 0 000-4',
  merge: 'M3 5h5v10H3zM12 5h5v10h-5zM8 10h4',
  audio: 'M4 8v4M7 5v10M10 7v6M13 4v12M16 8v4',
  subtitle: 'M3 4h14v12H3zM6 12h4M12 12h2M6 9h2M10 9h4',
  image: 'M3 4h14v12H3zM3 13l4-4 4 4 2-2 4 4M13 7.5h.01',
  picture: 'M5 2v13h13M2 5h13v13',
  record: 'M10 3a7 7 0 100 14 7 7 0 000-14M10 7.5a2.5 2.5 0 100 5 2.5 2.5 0 000-5',
  queue: 'M3 5h14M3 10h14M3 15h9',
  graph: 'M3 4h5v4H3zM12 12h5v4h-5zM8 6h3v8h1',
  preset: 'M4 6h7M15 6h1M4 14h1M9 14h7M13 4v4M7 12v4',
  info: 'M10 3a7 7 0 100 14 7 7 0 000-14M10 9v5M10 6.5h.01',
  set: 'M10 7a3 3 0 100 6 3 3 0 000-6M10 2v2M10 16v2M2 10h2M16 10h2M4.5 4.5l1.4 1.4M14.1 14.1l1.4 1.4M4.5 15.5l1.4-1.4M14.1 5.9l1.4-1.4',
  plus: 'M10 4v12M4 10h12',
  play: 'M6 4l10 6-10 6z',
  pause: 'M7 4v12M13 4v12',
  stop: 'M6 6h8v8H6z',
  copy: 'M7 7h10v10H7zM13 7V3H3v10h4',
  down: 'M10 3v10M6 9l4 4 4-4M3 17h14',
  x: 'M5 5l10 10M15 5L5 15',
  folder: 'M3 5h5l2 2h7v9H3z',
  retry: 'M16 10a6 6 0 11-2-4.5M16 3v3.5h-3.5',
  film: 'M3 4h14v12H3zM7 4v12M13 4v12M3 8h4M3 12h4M13 8h4M13 12h4',
  file: 'M6 3h6l4 4v10H6zM12 3v4h4',
  sliders: 'M4 6h12M4 10h12M4 14h12M8 4v4M13 8v4M7 12v4',
  code: 'M7 5L3 10l4 5M13 5l4 5-4 5',
  import: 'M10 3v9M6.5 8.5L10 12l3.5-3.5M4 16h12',
  open: 'M8 4H4v12h12v-4M11 4h5v5M16 4l-7 7',
  trash: 'M4 6h12M8 6V4h4v2M7 6v10h6V6',
  check: 'M4 10.5l4 4 8-9',
  clock: 'M10 3a7 7 0 100 14 7 7 0 000-14M10 6v4.5l3 2',
  warn: 'M10 3l8 14H2zM10 8v4M10 14.5h.01',
  star: 'M10 3.2l1.9 4.1 4.5.5-3.4 3.1.9 4.4L10 13.2 6.1 15.3l.9-4.4L3.6 7.8l4.5-.5z',
  up: 'M10 16V6M6 9.5L10 5.5 14 9.5',
  search: 'M8.5 4a4.5 4.5 0 100 9 4.5 4.5 0 000-9M12 12l4.5 4.5',
  save: 'M4 4h9l3 3v9H4zM7 4v4h6V4M7 16v-5h6v5',
  refresh: 'M16 10a6 6 0 11-1.8-4.3M16 3.5V7h-3.5',
  log: 'M5 3h10v14H5zM8 7h4M8 10h4M8 13h3',
  mic: 'M10 3.5a2.5 2.5 0 00-2.5 2.5v4a2.5 2.5 0 005 0V6A2.5 2.5 0 0010 3.5zM5.5 10a4.5 4.5 0 009 0M10 14.5V17M7.5 17h5',
  screen: 'M3 4h14v10H3zM8 16h4M10 14v2',
  stream: 'M4 14.5a8 8 0 0112 0M6.5 12a5 5 0 017 0M10 10.2h.01',
  back: 'M12 4L6 10l6 6',
} as const

export type IconName = keyof typeof P

const pageIcon: Record<string, IconName> = {
  home: 'home',
  transcode: 'transcode',
  compress: 'compress',
  trim: 'trim',
  merge: 'merge',
  audio: 'audio',
  subtitle: 'subtitle',
  image: 'image',
  picture: 'picture',
  info: 'info',
  advanced: 'sliders',
  filters: 'graph',
  import: 'import',
  record: 'record',
  queue: 'queue',
  settings: 'set',
}

export function pageIconName(page: string): IconName {
  return pageIcon[page] || 'file'
}

export function mediaIconName(f: Pick<Media, 'isImage' | 'hasVideo' | 'hasAudio' | 'hasSubtitle'>): IconName {
  if (f.isImage) return 'image'
  if (f.hasSubtitle && !f.hasVideo) return 'subtitle'
  if (f.hasVideo) return 'film'
  if (f.hasAudio) return 'audio'
  return 'file'
}

export function Icon({ name, size = 16, className }: { name: IconName, size?: number, className?: string }) {
  return (
    <svg className={className ? `i ${className}` : 'i'} width={size} height={size} viewBox="0 0 20 20" aria-hidden="true">
      <path d={P[name]} />
    </svg>
  )
}
