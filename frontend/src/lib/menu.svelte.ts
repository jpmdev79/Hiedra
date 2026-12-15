// App-wide context menu.

export interface MenuItem {
  label?: string
  action?: () => void
  danger?: boolean
  disabled?: boolean
  separator?: boolean
  heading?: boolean // dimmed, non-clickable label that opens a group
  hint?: string // dimmed text on the right, e.g. the target branch
}

export const menu = $state<{ x: number; y: number; items: MenuItem[] | null }>({ x: 0, y: 0, items: null })

export function openMenu(e: MouseEvent, items: MenuItem[]) {
  e.preventDefault()
  e.stopPropagation()
  menu.x = e.clientX
  menu.y = e.clientY
  menu.items = items
}

export function closeMenu() {
  menu.items = null
}
