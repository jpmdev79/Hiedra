// New releases: checked at start and every 6 hours; the tab bar shows a
// notice and the update dialog installs them.
import { App } from './backend'

export interface UpdateInfo {
  current: string
  latest: string
  available: boolean
  notes: string
  url: string
  asset: string
  target: string
  canInstall: boolean
  reason: string
}

export const updates = $state<{
  info: UpdateInfo | null
  checking: boolean
  installing: boolean
  error: string // last failure (check or install)
  open: boolean // update dialog shown
}>({ info: null, checking: false, installing: false, error: '', open: false })

const EVERY = 6 * 60 * 60 * 1000

// Automatic checks fail silently (offline, GitHub down); a manual one
// (from "About") reports the error.
export async function checkUpdate(manual = false) {
  if (updates.checking || updates.installing) return
  updates.checking = true
  try {
    updates.info = (await App.CheckUpdate()) as unknown as UpdateInfo
    updates.error = ''
  } catch (e) {
    if (manual) updates.error = String(e)
  } finally {
    updates.checking = false
  }
}

let started = false
export function startUpdateChecks() {
  if (started) return
  started = true
  checkUpdate()
  setInterval(checkUpdate, EVERY)
}

// On success the app restarts, so this only comes back on failure.
export async function installUpdate() {
  updates.installing = true
  updates.error = ''
  try {
    await App.InstallUpdate()
  } catch (e) {
    updates.error = String(e)
  } finally {
    updates.installing = false
  }
}
