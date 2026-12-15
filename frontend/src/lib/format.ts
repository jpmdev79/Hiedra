import { isLight } from './prefs.svelte'
import { i18n } from './i18n.svelte'

// Lane colours, indexed by Row.color modulo length; darker shades for the light themes.
const darkPalette = [
  '#5ab8ff', '#ff7aa3', '#86df8a', '#ffb862',
  '#bd98ff', '#56dccd', '#ff8a6a', '#e3d36a',
]
const lightPalette = [
  '#1d63b8', '#c2366f', '#2c7a3a', '#b86400',
  '#7a4fc9', '#0f7f80', '#c8461f', '#8c7200',
]

export function laneColor(i: number) {
  const p = isLight() ? lightPalette : darkPalette
  return p[i % p.length]
}

// Formatters for the interface language, made once per language.
const fmts: Record<string, { date: Intl.DateTimeFormat; rel: Intl.RelativeTimeFormat; time: Intl.DateTimeFormat }> = {}
function fmt() {
  return (fmts[i18n.lang] ??= {
    date: new Intl.DateTimeFormat(i18n.lang, {
      day: '2-digit', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit',
    }),
    rel: new Intl.RelativeTimeFormat(i18n.lang, { numeric: 'auto' }),
    time: new Intl.DateTimeFormat(i18n.lang, { hour: '2-digit', minute: '2-digit', second: '2-digit' }),
  })
}

export const fullDate = (unix: number) => fmt().date.format(unix * 1000)

// Time of day with seconds, from milliseconds.
export const clockTime = (ms: number) => fmt().time.format(ms)

export function relativeDate(unix: number): string {
  const secs = unix - Date.now() / 1000
  const steps: [Intl.RelativeTimeFormatUnit, number][] = [
    ['year', 31536000], ['month', 2592000], ['week', 604800],
    ['day', 86400], ['hour', 3600], ['minute', 60],
  ]
  for (const [unit, size] of steps) {
    if (Math.abs(secs) >= size) return fmt().rel.format(Math.round(secs / size), unit)
  }
  return fmt().rel.format(0, 'second')
}

export const shortHash = (h: string) => h.slice(0, 7)
