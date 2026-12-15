// Typed wrappers over the generated Wails bindings. The generated model
// classes are structurally identical to these interfaces; keeping our own
// types means the UI compiles before `wails build` regenerates bindings.
import * as App from '../../wailsjs/go/main/App'
import { tabs } from './tabs.svelte'

// Every call goes to the tab that is active when it is made, so an
// operation started in one tab can't land in another after a switch.
const cur = () => tabs.active

export interface Commit {
  hash: string
  parents: string[]
  authorName: string
  authorEmail: string
  authorTime: number
  subject: string
}

export interface Segment {
  from: number
  to: number
  color: number
}

export interface Row {
  col: number
  color: number
  up: Segment[] | null
  down: Segment[] | null
  width: number
}

export interface Ref {
  name: string
  kind: 'branch' | 'remote' | 'tag'
  target: string
}

export interface Head {
  hash: string
  branch: string
}

export interface Branch {
  name: string
  target: string
  current: boolean
  upstream?: string
  remote?: string
  remoteBranch?: string
  ahead: number
  behind: number
  gone: boolean
}

export interface Stash {
  ref: string
  hash: string
  message: string
  time: number
}

export interface Operation {
  kind: '' | 'merge' | 'rebase' | 'cherry-pick' | 'revert'
  ours: string
  theirs: string
  step: number
  total: number
}

export interface History {
  name: string
  root: string
  commits: Commit[] | null
  rows: Row[] | null
  refs: Ref[] | null
  head: Head
  branches: Branch[] | null
  stashes: Stash[] | null
  op: Operation
  remotes: string[] | null
  lastFetch: number // unix seconds, 0 = never
}

export interface FileChange {
  status: string
  path: string
  oldPath?: string
}

export interface CommitDetail extends Commit {
  committerName: string
  commitTime: number
  body: string
  files: FileChange[] | null
}

export const loadHistory = (hideRemotes: boolean) => App.LoadHistory(cur(), hideRemotes) as unknown as Promise<History>
export const commitDetail = (hash: string) => App.CommitDetail(cur(), hash) as unknown as Promise<CommitDetail>
export const fileDiff = (hash: string, path: string, oldPath = '') => App.FileDiff(cur(), hash, path, oldPath)

// File history (`git log --follow -- path`) and contents at a commit.
export interface FileCommit extends Commit {
  body: string
  status: string // A M D R C T
  path: string // the file's path in this commit
  oldPath?: string
}

export interface FileContent {
  text: string
  binary: boolean
  truncated: boolean
  size: number
}

export const fileTree = (rev: string) => App.FileTree(cur(), rev) as Promise<string[] | null>
export const fileLog = (rev: string, path: string) => App.FileLog(cur(), rev, path) as unknown as Promise<FileCommit[] | null>
export const fileAt = (hash: string, path: string) => App.FileAt(cur(), hash, path) as unknown as Promise<FileContent>

export interface CommandEvent {
  id: number
  command: string
  write: boolean
  start: number // unix ms
  running: boolean
  durationMs: number
  exitCode: number
  output: string
  error?: string
}

export const commandLog = () => App.CommandLog(cur()) as unknown as Promise<CommandEvent[]>

export interface Change {
  path: string
  oldPath?: string
  status: string // A M D R C T U ?
  conflict?: string // for conflicts: UU, AA, UD/DU (deleted by them/us), AU/UA, DD
}

export interface Status {
  staged: Change[]
  unstaged: Change[]
  conflicted: Change[]
}

export type HunkOp = 'stage' | 'unstage' | 'discard'

export const status = () => App.Status(cur()) as unknown as Promise<Status>
export const workingDiff = (c: Change, staged: boolean) => App.WorkingDiff(cur(), c as any, staged)
export const stage = (paths: string[]) => App.Stage(cur(), paths)
export const stageAll = () => App.StageAll(cur())
export const unstage = (paths: string[]) => App.Unstage(cur(), paths)
export const unstageAll = () => App.UnstageAll(cur())
export const discardPlan = (paths: string[]) => App.DiscardPlan(cur(), paths)
export const discard = (paths: string[]) => App.Discard(cur(), paths)
export const hunkPlan = (diff: string, hunk: number, op: HunkOp) => App.HunkPlan(cur(), diff, hunk, op)
export const applyHunk = (diff: string, hunk: number, op: HunkOp) => App.ApplyHunk(cur(), diff, hunk, op)
export const commit = (summary: string, body: string, amend: boolean, stageAllFirst: boolean) =>
  App.Commit(cur(), summary, body, amend, stageAllFirst)
export const lastCommitMessage = () => App.LastCommitMessage(cur())

export const WIP = '__wip__'

export interface ConflictSegment {
  conflict: boolean
  text?: string
  ours?: string
  base?: string
  theirs?: string
}

export interface Conflict {
  path: string
  segments: ConflictSegment[] | null
  hasOurs: boolean
  hasTheirs: boolean
  diff?: string // one side deleted the file: what the other changed since the merge base
}

export const checkout = (branch: string) => App.Checkout(cur(), branch)
export const checkoutDetached = (rev: string) => App.CheckoutDetached(cur(), rev)
export const trackRemote = (remoteRef: string) => App.TrackRemote(cur(), remoteRef)
export const createBranch = (name: string, rev: string, checkoutIt: boolean) => App.CreateBranch(cur(), name, rev, checkoutIt)
export const renameBranch = (from: string, to: string) => App.RenameBranch(cur(), from, to)
export const deleteBranchPlan = (name: string, force: boolean) => App.DeleteBranchPlan(cur(), name, force)
export const deleteBranch = (name: string, force: boolean) => App.DeleteBranch(cur(), name, force)
export const merge = (rev: string) => App.Merge(cur(), rev)
export const rebasePlan = (rev: string) => App.RebasePlan(cur(), rev)
export const rebase = (rev: string) => App.Rebase(cur(), rev)
export const abortPlan = () => App.AbortPlan(cur())
export const abort = () => App.Abort(cur())
export const continueOp = () => App.Continue(cur())
export const conflictFor = (path: string) => App.ConflictFor(cur(), path) as unknown as Promise<Conflict>
export const resolveWith = (side: 'ours' | 'theirs', paths: string[]) => App.ResolveWith(cur(), side, paths)
export const markResolved = (paths: string[]) => App.MarkResolved(cur(), paths)
export const saveResolution = (path: string, content: string) => App.SaveResolution(cur(), path, content)

export type PullMode = 'ff-only' | 'rebase' | 'merge'

export const fetchPlan = () => App.FetchPlan(cur())
export const fetchAll = () => App.Fetch(cur())
export const pullPlan = (mode: PullMode) => App.PullPlan(cur(), mode)
export const pull = (mode: PullMode) => App.Pull(cur(), mode)
export const pushPlan = () => App.PushPlan(cur())
export const push = () => App.Push(cur())
export const publishPlan = (remote: string) => App.PublishPlan(cur(), remote)
export const publish = (remote: string) => App.Publish(cur(), remote)

export type ResetMode = 'soft' | 'mixed' | 'hard'

export const stashPlan = (msg: string, untracked: boolean) => App.StashPlan(cur(), msg, untracked)
export const stash = (msg: string, untracked: boolean) => App.Stash(cur(), msg, untracked)
export const stashApply = (hash: string) => App.StashApply(cur(), hash)
export const stashPop = (hash: string) => App.StashPop(cur(), hash)
export const stashDropPlan = (hash: string) => App.StashDropPlan(cur(), hash)
export const stashDrop = (hash: string) => App.StashDrop(cur(), hash)
export const cherryPick = (hash: string) => App.CherryPick(cur(), hash)
export const revert = (hash: string) => App.Revert(cur(), hash)
export const resetPlan = (mode: ResetMode, hash: string) => App.ResetPlan(cur(), mode, hash)
export const reset = (mode: ResetMode, hash: string) => App.Reset(cur(), mode, hash)
export const tagPlan = (name: string, hash: string, msg: string, annotated: boolean) => App.TagPlan(cur(), name, hash, msg, annotated)
export const createTag = (name: string, hash: string, msg: string, annotated: boolean) =>
  App.CreateTag(cur(), name, hash, msg, annotated)
export const deleteTagPlan = (name: string) => App.DeleteTagPlan(cur(), name)
export const deleteTag = (name: string) => App.DeleteTag(cur(), name)
export const pushTagPlan = (remote: string, name: string) => App.PushTagPlan(cur(), remote, name)
export const pushTag = (remote: string, name: string) => App.PushTag(cur(), remote, name)

export interface ConfigEntry {
  scope: string // system, global, local, worktree, command
  origin: string
  key: string
  value: string
}

export interface ConfigChange {
  op: 'set' | 'unset' | 'remote-add' | 'remote-rename' | 'remote-remove' | 'remote-url'
  scope?: string
  key?: string
  value?: string
  name?: string
  newName?: string
  url?: string
}

export const config = () => App.Config(cur()) as unknown as Promise<ConfigEntry[]>
export const configPlan = (changes: ConfigChange[]) => App.ConfigPlan(cur(), changes as any)
export const applyConfig = (changes: ConfigChange[]) => App.ApplyConfig(cur(), changes as any)
