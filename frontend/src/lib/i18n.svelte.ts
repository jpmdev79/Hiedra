// Interface language. Texts are written in English in the code and passed
// through t(), which looks them up in the catalog of the current language
// (i18n/<lang>.ts, keyed by the English text) and falls back to English.
// To add a language: copy i18n/es.ts, translate the values and list it in
// `languages` and `catalogs`.
import { App } from './backend'
import es from './i18n/es'

export type Lang = 'en' | 'es'

// Shown in the language menu, each in its own language.
export const languages: [Lang, string][] = [
  ['en', 'English'],
  ['es', 'Español'],
]

const catalogs: Record<Lang, Record<string, string>> = { en: {}, es }

// The saved choice, else the system language if there is a catalog for it,
// else English.
function initial(): Lang {
  try {
    const v = localStorage.getItem('hiedra.lang')
    if (v && v in catalogs) return v as Lang
  } catch {}
  for (const l of navigator.languages ?? [navigator.language]) {
    const base = l.toLowerCase().split('-')[0]
    if (base in catalogs) return base as Lang
  }
  return 'en'
}

export const i18n = $state({ lang: initial() })

type Args = Record<string, string | number>

// Translate msg, then replace {name} placeholders with args. Reading
// i18n.lang makes callers in templates and $derived re-run on a change.
export function t(msg: string, args?: Args): string {
  const s = catalogs[i18n.lang][msg] ?? msg
  return args ? s.replace(/\{(\w+)\}/g, (m, k: string) => (k in args ? String(args[k]) : m)) : s
}

// Split an already translated message at its {placeholders}, for templates
// that style the values (e.g. <code>{name}</code>) without {@html}: each
// part is literal text, or a value with the placeholder name in `key`.
export function parts(msg: string, vals: Record<string, string>): { text: string; key?: string }[] {
  return msg.split(/(\{\w+\})/).map((part) => {
    const key = /^\{(\w+)\}$/.exec(part)?.[1]
    return key && key in vals ? { text: vals[key], key } : { text: part }
  })
}

// Singular or plural by n; both forms get {n} and args.
export function tn(n: number, one: string, other: string, args?: Args): string {
  return t(n === 1 ? one : other, { n, ...args })
}

function apply() {
  document.documentElement.lang = i18n.lang
  App.SetLanguage(i18n.lang).catch(() => {})
}

export function setLang(l: Lang) {
  i18n.lang = l
  try {
    localStorage.setItem('hiedra.lang', l)
  } catch {}
  apply()
}

// Tell the backend before anything asks it for messages.
export const langReady = App.SetLanguage(i18n.lang).catch(() => {})
document.documentElement.lang = i18n.lang
