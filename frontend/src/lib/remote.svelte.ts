// Fetch, pull, push and publish. Every action that talks to a remote is
// confirmed first, showing the exact command the backend will run.
import * as api from './api'
import type { Branch, History, PullMode } from './api'
import { confirm } from './confirm.svelte'
import { notify } from './notify.svelte'
import { t, tn } from './i18n.svelte'

export const remote = $state({ busy: '' }) // name of the running action

// A function so the labels follow the current language.
const pullModes = () => [
  {
    value: 'ff-only',
    label: t('Fast-forward only'),
    hint: t('Moves your branch up to the remote one. If you have commits the remote does not have, it does nothing.'),
  },
  { value: 'rebase', label: 'Rebase', hint: t('Puts your local commits on top of the remote ones. Linear history; rewrites your unpushed commits.') },
  { value: 'merge', label: 'Merge', hint: t('If both sides have new commits, creates a merge commit joining them.') },
]

// Extra guidance for failures that aren't about the repository itself.
export function explain(err: string): string {
  const e = err.toLowerCase()
  if (e.includes('could not read username') || e.includes('terminal prompts disabled') || e.includes('authentication failed')) {
    return (
      t('Git needs HTTPS credentials and Hiedra cannot ask for them. Set up a credential helper, for example:') +
      '\n' +
      '  • Windows (WSL): git config --global credential.helper "/mnt/c/Program Files/Git/mingw64/bin/git-credential-manager.exe"\n' +
      `  • ${t('Temporary cache:')} git config --global credential.helper "cache --timeout=3600"\n` +
      t('then run a fetch once from the terminal to save the username/token.')
    )
  }
  if (e.includes('permission denied (publickey)') || e.includes('passphrase')) {
    return (
      t('SSH could not authenticate. If your key has a passphrase, load it into ssh-agent before opening Hiedra:') +
      '\n  eval "$(ssh-agent -s)" && ssh-add\n' +
      t('then launch hiedra from that same terminal. Also check that the public key is in your account on the server.')
    )
  }
  if (e.includes('host key verification failed')) {
    return t('The SSH server is not trusted yet. Connect once from the terminal (e.g. {cmd}) and accept its fingerprint.', {
      cmd: 'ssh -T git@github.com',
    })
  }
  if (e.includes('could not resolve host') || e.includes('unable to access') || e.includes('timed out')) {
    return t('Could not connect to the server. Check your connection or the remote URL.')
  }
  if (e.includes('[rejected]') || e.includes('fetch first') || e.includes('non-fast-forward')) {
    return t('The remote has commits that you do not have. Pull first to integrate them, then push again.')
  }
  return ''
}

async function exec(name: string, fn: () => Promise<unknown>): Promise<string | null> {
  remote.busy = name
  try {
    await fn()
    return null
  } catch (e) {
    return String(e).replace(/^Error: /, '')
  } finally {
    remote.busy = ''
  }
}

function fail(err: string) {
  const help = explain(err)
  notify('error', help ? `${err}\n\n${help}` : err)
}

const current = (h: History): Branch | undefined => h.branches?.find((b) => b.current)

export async function fetchAll() {
  const ok = await confirm({
    title: 'Fetch',
    message: t(
      'Downloads new commits, branches and tags from all remotes. It does not touch your local branches or your files; it only updates the origin/* branches.',
    ),
    action: 'Fetch',
    danger: false,
    commands: [await api.fetchPlan()],
  })
  if (!ok) return
  const err = await exec('fetch', api.fetchAll)
  if (err) fail(err)
  else notify('info', t('Fetch completed.'))
}

// Fetch without asking, for an explicit refresh (F5 or the refresh
// button) to bring the ↑↓ counters up to date. The command is still
// logged in the console.
export async function refreshFetch() {
  if (remote.busy) return
  const err = await exec('fetch', api.fetchAll)
  if (err) fail(err)
}

export async function pull(h: History, mode: PullMode = 'ff-only') {
  const b = current(h)
  if (!b) return notify('error', t('HEAD is detached: check out a branch to pull.'))
  if (!b.upstream) return notify('error', t('{branch} has no upstream branch. Use Push to publish it.', { branch: b.name }))
  const r = await confirm({
    title: 'Pull',
    message: t('Downloads the new commits from {upstream} (a fetch) and integrates them into {branch}, which does change.', {
      upstream: b.upstream,
      branch: b.name,
    }),
    action: 'Pull',
    danger: false,
    choice: { label: t('How to integrate'), value: mode, options: pullModes() },
    preview: (_v, _c, m) => api.pullPlan(m as PullMode).then((c) => [c]),
  })
  if (!r) return
  const err = await exec('pull', () => api.pull(r.choice as PullMode))
  if (!err) return notify('info', t('{branch} updated from {upstream}.', { branch: b.name, upstream: b.upstream }))
  if (/fast-forward/i.test(err) && r.choice === 'ff-only') {
    // Diverged: offer the two ways to integrate.
    const again = await confirm({
      title: t('The branches have diverged'),
      message: t('{branch} and {upstream} each have commits the other does not, so it cannot just fast-forward. Choose how to integrate them:', {
        branch: b.name,
        upstream: b.upstream,
      }),
      action: 'Pull',
      danger: false,
      choice: { label: t('How to integrate'), value: 'rebase', options: pullModes().slice(1) },
      preview: (_v, _c, m) => api.pullPlan(m as PullMode).then((c) => [c]),
    })
    if (!again) return
    const err2 = await exec('pull', () => api.pull(again.choice as PullMode))
    if (err2) fail(err2)
    else notify('info', t('{branch} updated from {upstream}.', { branch: b.name, upstream: b.upstream }))
    return
  }
  fail(err)
}

export async function push(h: History) {
  const b = current(h)
  if (!b) return notify('error', t('HEAD is detached: check out a branch to push.'))
  let plan: string
  try {
    plan = await api.pushPlan()
  } catch (e) {
    if (String(e).includes('no-upstream')) return publish(h, b)
    return fail(String(e).replace(/^Error: /, ''))
  }
  const args = { branch: b.name, upstream: b.upstream ?? '' }
  const what = b.ahead
    ? tn(b.ahead, 'Pushes {n} commit from {branch} to {upstream}.', 'Pushes {n} commits from {branch} to {upstream}.', args)
    : t('{branch} has no new commits compared to {upstream} (as of the last fetch).', args)
  const warn = b.behind
    ? tn(
        b.behind,
        'Note: the remote has {n} commit that you do not have; the push will be rejected until you pull.',
        'Note: the remote has {n} commits that you do not have; the push will be rejected until you pull.',
      )
    : ''
  const ok = await confirm({
    title: 'Push',
    message: warn ? `${what} ${warn}` : what,
    action: 'Push',
    danger: false,
    commands: [plan],
  })
  if (!ok) return
  const err = await exec('push', api.push)
  if (err) fail(err)
  else notify('info', t('{branch} pushed to {upstream}.', args))
}

async function publish(h: History, b: Branch) {
  const remotes = h.remotes ?? []
  if (!remotes.length) {
    return notify('error', t('This repository has no remotes configured. Add one with: {cmd}', { cmd: 'git remote add origin <url>' }))
  }
  const r = await confirm({
    title: t('Publish branch'),
    message: t(
      '{branch} does not exist on any remote yet. It will be created there and set as upstream, so that Pull, Push and the ↑↓ counters work.',
      { branch: b.name },
    ),
    action: t('Publish'),
    danger: false,
    choice: { label: t('Remote'), value: remotes.includes('origin') ? 'origin' : remotes[0], options: remotes.map((r) => ({ value: r, label: r })) },
    preview: (_v, _c, rem) => api.publishPlan(rem).then((c) => [c]),
  })
  if (!r) return
  const err = await exec('push', () => api.publish(r.choice))
  if (err) fail(err)
  else notify('info', t('{branch} published to {remote}.', { branch: b.name, remote: r.choice }))
}
