// Live feed of git commands run by the backend, for the console.
import { Events } from '@wailsio/runtime'
import { commandLog, type CommandEvent } from './api'
import { tabs } from './tabs.svelte'

const MAX = 1000

export const commands = $state<{ list: CommandEvent[] }>({ list: [] })

// Insert or update by id, keeping the list ordered: a command's "finished"
// event replaces its "running" one.
function upsert(ev: CommandEvent) {
  const list = commands.list
  if (list.length === 0 || list[list.length - 1].id < ev.id) {
    list.push(ev)
    if (list.length > MAX) list.splice(0, list.length - MAX)
    return
  }
  const i = list.findLastIndex((e) => e.id === ev.id)
  if (i >= 0) {
    list[i] = ev
    return
  }
  // An old event (e.g. from the initial snapshot) arriving after newer ones.
  list.push(ev)
  list.sort((a, b) => a.id - b.id)
}

let subscribed = false

// loadCommands shows the active tab's log; live events from other tabs are
// ignored (each tab keeps its own log in the backend).
export async function loadCommands() {
  if (!subscribed) {
    subscribed = true
    Events.On('git:command', (e) => {
      const [id, ev] = e.data as [string, CommandEvent]
      if (id === tabs.active) upsert(ev)
    })
  }
  const id = tabs.active
  commands.list = []
  const log = await commandLog()
  if (id === tabs.active) for (const ev of log) upsert(ev)
}

export function clearCommands() {
  commands.list = []
}
