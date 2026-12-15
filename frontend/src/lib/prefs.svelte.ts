// View preferences remembered per machine (browser storage may be missing).

function load(key: string, fallback: boolean): boolean {
  try {
    const v = localStorage.getItem(`hiedra.${key}`)
    return v === null ? fallback : v === '1'
  } catch {
    return fallback
  }
}

function loadNum(key: string, fallback: number): number {
  try {
    const v = Number(localStorage.getItem(`hiedra.${key}`))
    return Number.isFinite(v) && v > 0 ? v : fallback
  } catch {
    return fallback
  }
}

function save(key: string, v: string) {
  try {
    localStorage.setItem(`hiedra.${key}`, v)
  } catch {}
}

// Light and dark themes; their colours live in style.css under :root[data-theme=…].
export const lightThemes = ['parchment', 'linen', 'sage'] as const
export const darkThemes = ['slate', 'moss', 'mocha'] as const
type Named = (typeof lightThemes)[number] | (typeof darkThemes)[number]
export type Theme = Named | 'system'

// Shown for 'system', and for the old 'light'/'dark' settings.
const defaultLight: Named = 'parchment'
const defaultDark: Named = 'slate'

const known = new Set<string>([...lightThemes, ...darkThemes, 'system'])

function loadTheme(): Theme {
  try {
    const v = localStorage.getItem('hiedra.theme') ?? ''
    if (known.has(v)) return v as Theme
    return v === 'light' ? defaultLight : defaultDark
  } catch {
    return defaultDark
  }
}

const darkQuery = window.matchMedia('(prefers-color-scheme: dark)')

export const prefs = $state({
  theme: loadTheme(),
  systemDark: darkQuery.matches,
  hideRemotes: load('hideRemotes', false),
  splitDiff: load('splitDiff', false),
  // Pane sizes in pixels.
  sidebar: loadNum('sidebar', 210),
  detail: loadNum('detail', 520),
  console: loadNum('console', 220),
  fhTree: loadNum('fhTree', 260), // file history: tree and commit list
  fhLog: loadNum('fhLog', 340),
  fhTreeHidden: load('fhTreeHidden', false),
  detailHidden: load('detailHidden', false), // graph: commit detail pane
})

export function setSplitDiff(v: boolean) {
  prefs.splitDiff = v
  save('splitDiff', v ? '1' : '0')
}

export function setFhTreeHidden(v: boolean) {
  prefs.fhTreeHidden = v
  save('fhTreeHidden', v ? '1' : '0')
}

export function setDetailHidden(v: boolean) {
  prefs.detailHidden = v
  save('detailHidden', v ? '1' : '0')
}

export function setSize(key: 'sidebar' | 'detail' | 'console' | 'fhTree' | 'fhLog', px: number) {
  prefs[key] = Math.round(px)
  save(key, String(prefs[key]))
}

export function setHideRemotes(v: boolean) {
  prefs.hideRemotes = v
  try {
    localStorage.setItem('hiedra.hideRemotes', v ? '1' : '0')
  } catch {}
}

// Theme actually shown, with 'system' resolved.
export const shownTheme = (): Named =>
  prefs.theme !== 'system' ? prefs.theme : prefs.systemDark ? defaultDark : defaultLight

export const isLight = () => (lightThemes as readonly string[]).includes(shownTheme())

function applyTheme() {
  document.documentElement.dataset.theme = shownTheme()
}

darkQuery.addEventListener('change', (e) => {
  prefs.systemDark = e.matches
  applyTheme()
})
applyTheme()

export function setTheme(t: Theme) {
  prefs.theme = t
  save('theme', t)
  applyTheme()
}
