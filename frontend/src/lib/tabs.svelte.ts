// Open repositories (tabs). Only the active tab is mounted; per-tab UI state
// worth keeping across switches (selection) lives here.
import * as App from '../../wailsjs/go/main/App'
import { notify } from './notify.svelte'

export interface Tab {
  id: string
  name: string
  path: string
}

export interface Recent {
  path: string
  name: string
  opened: number
}

export const tabs = $state<{ list: Tab[]; active: string; ready: boolean }>({ list: [], active: '', ready: false })

// Last selected commit (or WIP) per tab.
export const selections: Record<string, string | null> = {}

// Which view each tab shows: the commit graph or the file history.
export const views: Record<string, 'graph' | 'files'> = {}

// File history view state per tab.
export interface FileHistoryState {
  rev: string // branch, tag or commit whose tree is browsed; '' = HEAD
  path: string | null // selected file
  commit: string | null // selected commit in the file's history
  mode: 'diff' | 'file' // right pane: the commit's diff or the whole file
  open: string[] // expanded folders
  filter: string
}

export const fileHistories = $state<Record<string, FileHistoryState>>({})

export async function loadTabs() {
  const t = (await App.GetTabs()) as unknown as { list: Tab[]; active: string }
  tabs.list = t.list ?? []
  tabs.active = t.active
  tabs.ready = true
}

export function activate(id: string) {
  if (id === tabs.active) return
  tabs.active = id
  App.SetActive(id)
}

export async function openRepo(path: string) {
  try {
    const t = (await App.OpenRepo(path)) as unknown as Tab
    if (!tabs.list.some((x) => x.id === t.id)) tabs.list.push(t)
    tabs.active = t.id
  } catch (e) {
    notify('error', String(e))
  }
}

export async function pickAndOpen() {
  const path = await App.PickFolder()
  if (path) await openRepo(path)
}

export async function closeTab(id: string) {
  await App.CloseRepo(id)
  delete selections[id]
  await loadTabs()
}

export async function moveTab(id: string, to: number) {
  const i = tabs.list.findIndex((t) => t.id === id)
  if (i < 0 || to < 0 || to >= tabs.list.length) return
  const [t] = tabs.list.splice(i, 1)
  tabs.list.splice(to, 0, t)
  await App.MoveTab(id, to)
}

// Gives a repository a custom tab name ('' restores the folder name).
export async function renameTab(id: string, name: string) {
  const t = (await App.RenameTab(id, name)) as unknown as Tab
  const tab = tabs.list.find((x) => x.id === id)
  if (tab) tab.name = t.name
}

// Folder name of a repository, the tab name it has unless renamed.
export const folderName = (path: string) => path.split(/[\\/]/).pop() || path

export const recents = () => App.Recents() as unknown as Promise<Recent[]>
export const forgetRecent = (path: string) => App.ForgetRecent(path)
