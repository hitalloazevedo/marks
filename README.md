# marks

A simple CLI tool written in Go to preview Markdown files in your browser with GitHub-style rendering.

`marks` reads a markdown file, converts it to HTML, applies GitHub markdown styling, creates a temporary HTML file, and opens it automatically in your default browser.

---

## Features

- Preview Markdown files in browser
- GitHub-style markdown rendering (light and dark, follows your system)
- GitHub Flavored Markdown: tables, task lists, strikethrough, autolinks, footnotes, definition lists
- GitHub alerts (`> [!NOTE]`, `> [!TIP]`, `> [!IMPORTANT]`, `> [!WARNING]`, `> [!CAUTION]`)
- Syntax highlighting for fenced code blocks, with a copy button
- Mermaid diagrams (```` ```mermaid ````), click a diagram to toggle full size
- Sticky table of contents with current-section highlight
- YAML front matter shown as a small table
- Relative images and links resolve against the markdown file's folder
- Live reload with `-w`: the page updates as you save, and keeps its scroll position
- No local server required (not even in watch mode)
- Automatic browser opening
- Lightweight and fast
- Written in Go

---

## Installation

## Option 1: Install with npm

```bash
npm install -g @hitalloazevedo/marks
```

This installs a prebuilt binary for macOS, Linux and Windows (x64 and arm64), so you don't need Go. Node.js 16 or newer is required. You can also run it without installing:

```bash
npx @hitalloazevedo/marks README.md
```

---

## Option 2: Install from binary release

Download the latest release from:

https://github.com/hitalloazevedo/marks/releases/latest

After downloading:

```bash
chmod +x marks
mv marks ~/.local/bin/marks
```

Make sure `~/.local/bin` is in your PATH.

### zsh

```bash
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc
```

### bash

```bash
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
```

---

## Option 3: Build locally

Clone repository:

```bash
git clone https://github.com/hitalloazevedo/marks.git
cd marks
```

Install dependencies:

```bash
go mod tidy
```

Run install script:

```bash
chmod +x install.sh
./install.sh
```

This script will:

- build the binary
- install it to:

```bash
~/.local/bin/marks
```

---

## Uninstall

If you installed with the script or from a binary release, remove the binary:

```bash
chmod +x uninstall.sh
./uninstall.sh
```

This deletes `~/.local/bin/marks`. If you installed with npm, run `npm uninstall -g @hitalloazevedo/marks` instead.

---

## Usage

Preview a markdown file:

```bash
marks README.md
```

Preview any markdown file:

```bash
marks docs/setup.md
```

What happens:

1. Reads markdown file
2. Converts markdown to HTML
3. Applies GitHub markdown CSS styling
4. Creates temporary HTML file
5. Opens file in your default browser

No server is started.

### Live reload

Keep `marks` running and reload the page whenever the file is saved:

```bash
marks -w notes.md      # or --watch
```

`marks` checks the file every 100 ms. The open tab reloads shortly after you save and stays at the same scroll position. A **Live** badge in the top bar shows that the file is being watched. Press `Ctrl+C` to stop: the temp files are removed and the badge changes to **Stopped**.

This also works with editors that save by writing a new file and renaming it over the old one (vim, JetBrains).

Watch mode still starts no server and opens no port. Next to the page, `marks` writes a small script with a version number, and the page loads that script again every 100 ms to see whether the version has changed.

---

## Example

```bash
marks notes.md
```

The browser opens a temporary rendered HTML preview automatically.

---

## Development

Run directly without installation:

```bash
go run . README.md
```

Build manually:

```bash
go build -o marks
```

---

## Releasing

Versions follow [semantic versioning](https://semver.org) and are bumped automatically from commit messages, written as [Conventional Commits](https://www.conventionalcommits.org):

| Commit message | Bump |
| --- | --- |
| `fix: keep scroll position on reload` | patch: 1.2.1 → 1.2.2 |
| `feat: add KaTeX support` | minor: 1.2.1 → 1.3.0 |
| `feat!: drop the -w flag` or a `BREAKING CHANGE:` footer | major: 1.2.1 → 2.0.0 |
| `docs:`, `chore:`, `test:`, `refactor:`, `ci:` | no release |

When pull requests are squash-merged, the PR title becomes the commit message, so the title is what counts.

After each push to `main`, [release-please](https://github.com/googleapis/release-please) opens or updates a release PR with the next version and a changelog. Merging that PR tags the version, creates the GitHub release with binaries for every platform, and publishes the npm packages (the repo needs an `NPM_TOKEN` secret).

To build the npm packages locally without publishing:

```bash
node npm/build.mjs 1.2.1   # output in npm/dist/
```

---

## Dependencies

- github.com/yuin/goldmark
- github.com/alecthomas/chroma/v2 (syntax highlighting)
- github.com/pkg/browser

Install with:

```bash
go mod download
```

Mermaid is loaded from the jsDelivr CDN only when a document contains a diagram. Offline, the diagram source is shown instead.

---

## Project structure

```bash
.
├── marks.go          # CLI: flags, temp HTML, open browser, watch mode
├── render.go         # markdown → HTML (extensions, highlighting, alerts, TOC)
├── render_test.go
├── watch_test.go
├── install.sh
├── uninstall.sh
├── npm/              # npm packaging: launcher and build script (published by CI on tag)
├── static/
│   ├── github-markdown.css
│   ├── marks.css     # layout, tables, code blocks, diagrams
│   ├── marks.js      # anchors, copy buttons, TOC highlight
│   └── page.html     # page template
```

---

## Future improvements

- math (KaTeX)
- custom themes
- export to HTML file

---

## License

MIT

## Screenshot
<img width="1920" height="965" alt="image" src="https://github.com/user-attachments/assets/b07e91e9-bc74-4818-9ee4-e0468c3334f7" />

