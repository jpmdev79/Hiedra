# Hiedra

A visual git client for local repositories, in the style of GitKraken: branch
graph, hunk-by-hunk staging, merge and rebase with a conflict editor, remotes,
stash, tags and git configuration, all from one window.

Its defining trait is **transparency**: every click runs real `git` commands
and the app shows them to you. A console shows the exact command (ready to copy
and paste into a terminal) along with its output, and every operation that is
destructive or talks to a remote server shows you beforehand what it is about
to run and asks for confirmation.

Built with Go + [Wails 3](https://v3.wails.io) and Svelte 5 + TypeScript. It uses
the `git` installed on your system, so it respects your configuration, your
hooks and your credentials.

![Commit graph](docs/screenshots/grafo.png)

## Contents

- [Features](#features)
- [Installation](#installation)
- [Usage](#usage)
- [Keyboard shortcuts](#keyboard-shortcuts)
- [Where it stores its data](#where-it-stores-its-data)
- [Development](#development)

## Features

### History

- **Commit graph** with colored lanes, curves at forks and merges, and labels
  for local branches, remote branches and tags. The current branch is marked
  and, when a local branch matches its remote, they are shown together (☁).
- **Commit details**: full message, author, date, SHA (copyable), parents
  (navigable), changed files and their diff.
- **Unified or side-by-side diff**, with line numbers.
- **Syntax highlighting** in diffs, files and the conflict editor (PHP, Go,
  JS/TS, JSX/TSX, Vue, HTML, CSS/SCSS/Less, C#, Java, Python, JSON, YAML, XML,
  SQL, Markdown, shell, Dockerfile and Makefile), using Hiedra's palette in
  every theme.
- **Six themes**, picked from the theme menu (sun/moon icon) in the tab bar:
  three light ones in cream and paper tones (Parchment, Linen, Sage) and three
  soft dark ones (Slate, Moss, Mocha), or *Match system*.
- **Search** (Ctrl+F) by message, author, hash or branch/tag name. It
  highlights matches, dims everything else and jumps between them without
  breaking the graph.
- **Hide remote branches** from the graph.
- **Automatic refresh**: if you commit, check out or edit files from the
  terminal or your editor, the view updates by itself.

### File history

![File history](docs/screenshots/historial-fichero.png)

The equivalent of `git log -p --follow -- <file>`, in the **File history**
view (selector next to the branch, in the header):

- **File tree** of the branch, remote, tag or commit you choose, with a name
  filter.
- **Commits that touch the file**, following renames: commits from before the
  rename also appear, with the old name shown.
- **What each commit did to it**: message, author, date and SHA, and below it
  the diff of that file (unified or side by side) or the **whole file** as it
  was at that commit.
- It also opens with right-click → *View file history* from a commit's details
  or from the uncommitted changes, or with the *History* button above the diff.
  *Show in graph* (or double-clicking the commit) takes you back.

### Uncommitted changes

![Changes panel](docs/screenshots/working-tree.png)

- **`// WIP` row** above HEAD with the number of changed files.
- **Unstaged** and **Staged** lists. Stage and unstage per file, everything,
  or **per hunk** right from the diff.
- **Discard** changes to a file or a hunk, with confirmation.
- **Commit box**: summary (warns past 72 characters), description, **amend**
  of the last commit, "Stage all and commit", and Ctrl+Enter to submit. The
  draft is kept even if you browse other commits.
- **Stash** your changes, with a message and optionally including new
  (untracked) files.

### Branches, merge and rebase

- **Sidebar** with local branches (grouped by folder, with ↑↓ relative to
  their remote), tags and stashes. Click: jump to the commit. Double-click:
  check out (on a stash: apply it).
- **Context menu** (right-click) on commits and branches:
  check out (a branch, a detached commit, or a remote branch as a local
  branch), create / rename / delete branch, **merge** into the current branch,
  **rebase** the current branch onto another, **cherry-pick**, **revert**,
  **reset** (soft, mixed or hard, with an explanation), create tag and copy
  SHA.
- When a merge, rebase, cherry-pick or revert stops because of conflicts, a
  **banner** appears with *Abort* and *Continue*.
- **Three-pane conflict editor** (PhpStorm style): *Ours* | *Result*
  (editable) | *Theirs*, aligned by blocks. For each conflict you can accept
  one side, both, or edit by hand; non-conflicting changes are already merged
  in.

![Conflict editor](docs/screenshots/conflictos.png)

### Remotes

- **Fetch**, **Pull** and **Push** from the header, with the commits ahead and
  behind and the time of the last fetch.
- Pull is **fast-forward only** by default. If the branches have diverged, it
  offers rebase or merge, explaining each one.
- **Publish** a new branch (`git push -u`), choosing the remote.
- **Push tags**.
- **Every remote action asks for confirmation** and shows the exact command.
- If authentication fails, it explains how to set up credentials.

### Multiple repositories

- **Tabs**, one per repository, restored when you reopen the app.
- **Rename a tab** (double-click it, or right-click → *Rename tab…*) when the
  folder name alone doesn't say which project it is (`back`, `front`…). The
  name is remembered for that repository, also in the recent list.
- **Recent repositories** on the welcome screen and in the "+" button.

### Language

The interface is in **English** by default and also available in **Spanish**
(Español), including the messages that come from the backend. On first run it
follows the system language (Spanish if the system is in Spanish, English
otherwise); you can change it any time from the language menu (globe icon) in
the tab bar.

### Git configuration

![Settings](docs/screenshots/configuracion.png)

With the ⚙ button in the header you can edit the **global** and the
**repository** configuration side by side, seeing which one applies, with an
explanation for each field:

- Identity: `user.name`, `user.email`.
- Repository remotes: add, rename, remove, change the URL and convert between
  HTTPS and SSH.
- Credentials and editor: `credential.helper`, `core.editor`, `core.autocrlf`.
- Advanced table with **all** keys, their scope and their origin.

Changes are not applied until you press **Save**, which shows the
`git config` / `git remote` commands that are about to run.

### Command console

Bottom panel with every git command the app runs: the exact command, whether
it succeeded or failed, how long it took and its output (click to expand). By
default it shows the ones that modify the repository; with the **Reads**
checkbox you also see the queries (`log`, `show`, `diff`…).

## Installation

Prebuilt versions are in the repository's **Releases** section.

### Linux / WSL2

Requirements: `git`, GTK 3 and WebKitGTK 4.1. On Debian/Ubuntu:

```sh
sudo apt install git libgtk-3-0 libwebkit2gtk-4.1-0
```

Installation:

```sh
chmod +x hiedra-linux-amd64
mv hiedra-linux-amd64 ~/.local/bin/hiedra    # or any folder in your PATH
```

On **WSL2** the window shows up in Windows thanks to WSLg (Windows 10 21H2+ or
11). Use this version for repositories that live **inside** WSL
(`~/projects/...`): it is much faster than accessing them from Windows.

> If the terminal shows `libEGL warning: ... Permission denied`, add your user
> to the `render` group (`sudo usermod -aG render $USER`) and restart WSL
> (`wsl --shutdown`) so that WebKit uses the GPU. The warnings are harmless.

### Windows

Requirements:

- [Git for Windows](https://git-scm.com/download/win), which includes the
  credential manager.
- WebView2, which already ships with Windows 10 and 11.

Download `hiedra-windows-amd64.exe` and run it. Since the executable is not
signed, SmartScreen may warn you the first time ("More info" → "Run anyway").

Use this version for repositories on the Windows drive (`C:\...`). For
repositories inside WSL, the Linux version is a better fit.

### macOS

Requirements: `git`. Apple's comes with the Command Line Tools
(`xcode-select --install`) and includes the keychain credential manager
(`osxkeychain`). Homebrew's works too. Nothing else is needed: the window uses
the system WebKit. It runs on Intel and Apple Silicon (macOS 12+).

Download `hiedra-macos-universal.zip`, unzip it and move `Hiedra.app` to
*Applications*. Since the app is not signed, the first time macOS will say it
cannot open it or that it "is damaged". Remove the quarantine flag:

```sh
xattr -dr com.apple.quarantine /Applications/Hiedra.app
```

or right-click the app → *Open* → *Open*.

On macOS the app is a bundle (`Hiedra.app`), not a single executable, so
the terminal command is a link to the executable inside it, as with VS Code's
`code`. To create it, open *About Hiedra* (ⓘ) and press **Install the 'hiedra'
terminal command**: it creates `/usr/local/bin/hiedra` (macOS asks for your
password if needed). Updates keep it working; if you move `Hiedra.app`,
press it again. To do it by hand instead:

```sh
sudo mkdir -p /usr/local/bin
sudo ln -sf /Applications/Hiedra.app/Contents/MacOS/Hiedra /usr/local/bin/hiedra
```

### Updates

Hiedra checks GitHub for a new version at startup and then every 6 hours. If
there is one, **New version X.Y.Z** appears in the tab bar. Clicking it shows
you what's new, what will be downloaded and which file gets replaced; **Update
and restart** downloads it, verifies it against `SHA256SUMS`, replaces the
installation and reopens with your tabs. You can also check for updates
manually in *About Hiedra* (ⓘ).

- **Linux / WSL2**: the binary is replaced (for example `~/.local/bin/hiedra`).
  If it is in a folder your user cannot write to, such as `/usr/local/bin`,
  the button opens the download page instead.
- **Windows**: the running `.exe` is renamed to `.exe.old` and deleted on the
  next start.
- **macOS**: `Hiedra.app` is replaced. As long as releases do not include the
  macOS `.zip`, you will see the notice with a link to the download page.

## Usage

```sh
hiedra                 # opens the repo in the current folder (or your saved tabs)
hiedra ~/projects/foo  # opens that repo (in a new tab if you already had others)
hiedra -f .            # stays attached to the terminal and shows the logs
```

On Linux and macOS, Hiedra detaches from the terminal at startup (like
`code .`) and gives you the prompt back. Its messages go to the log (see
[Where it stores its data](#where-it-stores-its-data)). If you open it from
the Dock or Finder instead of the terminal, it restores your saved tabs.

### Common workflows

| I want to… | How |
|---|---|
| Make a commit | Select the `// WIP` row, *Stage* the files or hunks you want, write the summary and press Ctrl+Enter. |
| Commit only part of a file | In the diff of the WIP row, press *Stage hunk* on the hunk you want. |
| Switch branches | Double-click the branch in the sidebar. |
| Create a branch | Right-click a commit or a branch → *Create branch here…*. |
| Merge a branch | Right-click it → *Merge X into main*. If there are conflicts, *Resolve…* on each file and then *Continue*. |
| Get changes from the server | *Fetch* to see what's there, *Pull* to integrate it. |
| Push my commits | *Push* (or *Publish* if the branch is new). |
| Save changes for later | *Stash* button next to the commit box; get them back by double-clicking the stash. |
| Undo a commit that was already pushed | Right-click → *Revert* (creates a commit that undoes it). |
| Undo local commits | Right-click the target commit → *Reset main to this commit…* and choose soft, mixed or hard. |
| See how a file has changed | *File history* in the header → pick the file in the tree and then a commit. Or right-click the file → *View file history*. |
| See what the app has done | Expand the bottom console; turn on *Reads* to see everything. |

## Keyboard shortcuts

| Shortcut | Action |
|---|---|
| ↑ / ↓, PgUp / PgDn | Move through the graph |
| ↑ / ↓ | Move through a file's commits (in *File history*) |
| Ctrl+F | Search the history |
| Enter / Shift+Enter | Next / previous result |
| Esc | Close the search, the menu or the dialog |
| Ctrl+Enter | Commit (in the commit box) |
| Ctrl+Tab / Ctrl+Shift+Tab | Next / previous tab |
| Middle-click on a tab | Close it |

On macOS, Cmd+F and Cmd+Enter work the same as Ctrl+F and Ctrl+Enter.
Switching tabs uses Ctrl+Tab, as in the browser.

## Where it stores its data

| What | Where |
|---|---|
| Open tabs and recent repositories | Linux: `~/.config/hiedra/state.json`<br>macOS: `~/Library/Application Support/hiedra/state.json`<br>Windows: `%AppData%\hiedra\state.json` |
| App log | Linux: `~/.cache/hiedra/hiedra.log`<br>macOS: `~/Library/Caches/hiedra/hiedra.log` |
| Panel sizes, diff mode, filters, theme, language | The window's local storage |

Hiedra does not store passwords or tokens: it uses git's credential manager.

## Development

Requirements: Go 1.25+, Node 20+ and the Wails 3 CLI (`wails3`). Also, on Linux,
`build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev`, and on macOS,
the Xcode Command Line Tools (`xcode-select --install`).

### Building on Linux / WSL2 step by step

Tested on Ubuntu 26.04 under WSL2. On native Linux the steps are the same,
skipping the first one.

**1. WSL2 with WSLg.** From PowerShell on Windows, update WSL to get WSLg
(which shows Linux windows on the Windows desktop):

```powershell
wsl --update
wsl --shutdown
wsl --version     # there must be a "WSLg version" line
```

**2. System dependencies** (C compiler, GTK and WebKit headers, and git):

```sh
sudo apt update
sudo apt install -y build-essential pkg-config git curl \
  libgtk-3-dev libwebkit2gtk-4.1-dev
```

**3. Go 1.25 or later.** The `golang-go` package in some Ubuntu releases is
too old; the most reliable option is the official tarball (check the latest
version at <https://go.dev/dl/>):

```sh
curl -LO https://go.dev/dl/go1.25.5.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.25.5.linux-amd64.tar.gz
rm go1.25.5.linux-amd64.tar.gz
```

Add Go and the folder where `go install` puts binaries to your PATH, in
`~/.bashrc` or `~/.zshrc`:

```sh
export PATH="$PATH:/usr/local/go/bin:$HOME/go/bin"
```

Open a new terminal (or `source ~/.zshrc`) and check with `go version`.

**4. Node 20 or later.** With [nvm](https://github.com/nvm-sh/nvm):

```sh
curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v0.40.3/install.sh | bash
# open a new terminal
nvm install --lts
node -v    # v20 or later
```

If your Ubuntu already ships Node 20+ (`apt-cache policy nodejs`),
`sudo apt install -y nodejs npm` works too.

**5. Wails CLI** (v3, the same version `go.mod` uses):

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0
wails3 doctor
```

`wails3 doctor` checks for GTK 4 and WebKitGTK 6.0, the Wails 3 default.
Hiedra still builds against GTK 3 and WebKitGTK 4.1 (the `gtk3` tag, which
the build adds by itself), so if it only reports those as missing, ignore it.

**6. Clone the repository** inside the WSL file system (under `~`, not in
`/mnt/c/...`, which is much slower):

```sh
mkdir -p ~/projects && cd ~/projects
git clone https://github.com/jpmdev79/hiedra.git
cd hiedra
```

**7. Build.** `wails3 build` installs the frontend dependencies
(`npm install`), generates the bindings, builds the frontend and bundles it
into the Go binary:

```sh
wails3 build
```

The result is a single executable at `bin/hiedra`. Try it with
`./bin/hiedra -f .`

**8. Install** it into a folder in your PATH:

```sh
mkdir -p ~/.local/bin
cp bin/hiedra ~/.local/bin/hiedra
hiedra ~/projects/some-repo
```

On Ubuntu, `~/.local/bin` is added to the PATH when a new session starts if the
folder exists; if not, add it as in step 3.

**Common problems**

- `wails3: command not found` or `go: command not found`: the `export PATH`
  from step 3 is missing, or you have not opened a new terminal.
- `Package gtk+-3.0 was not found` or `gcc: not found`: step 2 is missing.
- No window appears or you get `cannot open display`: WSLg is not active;
  repeat step 1 and check that `echo $DISPLAY $WAYLAND_DISPLAY` is not empty.
- `libEGL warning` messages: see the note in *Installation → Linux / WSL2*.

### Other tasks

```sh
# development with hot reload (opens the saved tabs, or this repository)
wails3 dev

go test ./internal/...      # tests (they create temporary repos; they don't touch your ~/.gitconfig)
go generate ./...           # after adding or changing exported Session methods

# distribution builds, into bin/
wails3 build                # Linux: bin/hiedra
wails3 build GOOS=windows   # Windows: bin/hiedra.exe
```

The build tasks are in `Taskfile.yml` and `build/*/Taskfile.yml`
(`wails3 task --list` shows them).

The macOS version **can only be built on a Mac** (Wails does not
cross-compile to macOS); releases get it from a GitHub workflow (see
[Publishing a release](#publishing-a-release)). On your own Mac:

```sh
wails3 task darwin:package:universal
# produces bin/Hiedra.app (Intel + Apple Silicon); for the release:
ditto -c -k --keepParent bin/Hiedra.app hiedra-macos-universal.zip
```

The executable inside the bundle is `Hiedra.app/Contents/MacOS/Hiedra`. To use
it on your own Mac, copy `bin/Hiedra.app` to `/Applications` (since you
built it yourself, macOS does not quarantine it), open it and install the
terminal command from *About Hiedra* (see [macOS](#macos)). Do it from the
copy in `/Applications`: the link points at the app it was installed from.

### Publishing a release

Every release published on GitHub is what installed apps offer as an update.
You need a fine-grained GitHub token with **Contents: Read and write**
permission on the repository. From the repo root, on `main` and with no
pending changes:

```sh
read -rs GITHUB_TOKEN && export GITHUB_TOKEN   # paste the token (it is not echoed)
go run ./internal/release 2.1.0                # or -dry-run to try it without publishing
```

The command:

1. Checks that the version is newer than the one in `build/config.yml`, that you are
   on `main` with no uncommitted changes, that `main` is not behind `origin`
   and that the tag does not exist yet.
2. Bumps the version in `build/config.yml` and its copies in the macOS
   `Info.plist` files and the Windows metadata, makes the commit
   "Release v2.1.0" and creates the tag.
3. Builds Linux and Windows into `dist/v2.1.0/` and generates `SHA256SUMS`.
4. Shows you the files, the notes (the commit subjects since the previous
   release; use `-notes file.md` to write them yourself) and what it will do,
   and asks **Publish? [y/N]**. Unless you answer `y` (or `yes`), it undoes the commit
   and the tag. With `-dry-run` it stops here, leaves the files in `dist/` and
   undoes the commit and the tag.
5. Creates the release on GitHub as a draft and uploads the files to it, runs
   `git push origin main v2.1.0` and publishes the draft. If creating the
   draft or an upload fails, it deletes the draft and undoes the commit and
   the tag, so nothing is published.

macOS is added by the **macOS build** GitHub workflow
(`.github/workflows/macos.yml`): when the release is published, it builds
`Hiedra.app` on a GitHub Mac, uploads `hiedra-macos-universal.zip` and adds
its line to `SHA256SUMS`. It takes a few minutes, during which Macs simply
don't see the update yet. If it fails, run it again from the *Actions* tab
(*Run workflow*, with the tag, e.g. `v2.1.0`); without a tag it only builds
and leaves the zip as an artifact of the run, which is a way to check the Mac
build. You can still attach a zip built on your own Mac with
`-mac hiedra-macos-universal.zip`; the workflow then replaces it.

To test an update end to end without publishing, serve `dist/vX.Y.Z/` along
with a `latest.json` in the format of GitHub's releases API and start Hiedra
with `HIEDRA_UPDATE_API=http://localhost:8765/latest.json`. With that variable
a `wails3 dev` build can be updated too.

### Structure

| Path | Contents |
|---|---|
| `main.go`, `app.go` | Startup, tabs, recent repositories and persisted state |
| `session*.go` | One open repository: everything the UI can do with it |
| `app_bind_gen.go` | Generated by `internal/genbind`: wrappers with the tab id for Wails |
| `frontend/bindings` | Generated by `wails3 generate bindings` (part of every build); `frontend/src/lib/backend.ts` wraps them |
| `Taskfile.yml`, `build/` | Build tasks and assets; `build/config.yml` holds the version |
| `internal/git` | Layer over the git CLI: reads, write commands and a log of every run |
| `internal/graph` | Graph lane computation (pure and tested) |
| `internal/watch` | Watches `.git` and the working tree with fsnotify |
| `internal/update`, `update.go` | Look for new versions on GitHub, verify and install them |
| `internal/release` | Command to publish a release (build, upload, create the release) |
| `internal/i18n` | Translations of backend messages (catalogs keyed by the English text, e.g. `es.go`) |
| `frontend/src/lib/i18n.svelte.ts`, `frontend/src/lib/i18n/` | UI translations: the English text is the key and `es.ts` maps it to Spanish. To add a language, copy `es.ts` |
| `frontend/src` | Svelte 5 UI: graph, panels, dialogs, console, settings |

Every git command is a `git.Cmd` value that can be **shown before it runs**.
That is how the confirmation dialogs show exactly what is going to happen.
