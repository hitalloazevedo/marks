---
title: Live reload on file changes
status: Implemented (polling at 100 ms on both sides)
date: 2026-12-04
---

# Live reload on file changes

## Summary

Add a `--watch` (`-w`) flag. With it, `marks` keeps running after it opens the browser. When the markdown file changes, it renders the file again, and the open tab reloads by itself and stays at the same scroll position.

The plan keeps the project's main promise, **no local server**. The page stays a `file://` page, and `marks` opens no port.

This covers two items on the README roadmap, *live reload on file changes* and *watch mode*. Both are this one feature.

```bash
marks -w notes.md     # open, then live-reload on every save (Ctrl+C to stop)
marks notes.md        # unchanged: render once and exit
```

> [!NOTE]
> Without `-w`, nothing changes. The output is the same and the process still exits right away.

---

## Why it is not trivial today

`marks` writes `marks-XXXX.html` to the temp folder, opens it, and exits ([marks.go](../../marks.go)). Live reload needs two things it doesn't have yet:

1. **A process that keeps running** and watches the file. That part is easy.
2. **A way to tell the open tab that something changed.** This is the hard part. A `file://` page can't `fetch()` another `file://` URL in Chrome, and with no server there's nothing to push an event from.

A classic `<script src="file:///…">` tag *is* allowed to load from a `file://` page. Script tags aren't subject to the fetch/CORS rules. The proposal uses that.

---

## Design

### Overview

In watch mode, `marks` writes a small **sidecar script** next to the temp HTML:

```js
// marks-XXXX.live.js
__marksLive(7);
```

The number is a version counter, and `marks` increments it on every render. The page holds the version it was rendered with. About twice a second it adds a `<script>` tag that loads the sidecar again. When the version it reads is different, the page reloads.

```mermaid
sequenceDiagram
    participant E as Editor
    participant M as marks -w
    participant T as Temp folder
    participant B as Browser tab

    M->>T: write marks-XXXX.html (version 1)
    M->>T: write marks-XXXX.live.js → __marksLive(1)
    M->>B: open file://…/marks-XXXX.html
    loop every 500 ms
        B->>T: load live.js?t=now
        T-->>B: __marksLive(1) (same, do nothing)
    end
    E->>M: file saved (mtime/size changed)
    M->>T: rewrite marks-XXXX.html (version 2)
    M->>T: rewrite marks-XXXX.live.js → __marksLive(2)
    B->>T: load live.js?t=now
    T-->>B: __marksLive(2) (changed)
    B->>B: save scroll position, location.reload()
    B->>T: load marks-XXXX.html (version 2), restore scroll
```

### Why this approach

| | **A. Sidecar script polling** (proposed) | B. Localhost server + SSE | C. `<meta refresh>` every N seconds |
|---|---|---|---|
| Keeps "no server" promise | ✅ | ❌ opens a port | ✅ |
| New Go dependencies | none | none (`net/http`) | none |
| Reload latency | ≤ 500 ms | instant | N seconds, and on every tick |
| Reloads only when the file changed | ✅ | ✅ | ❌ flickers all the time |
| Relative images keep working | ✅ (`<base>` unchanged) | ⚠️ server must also serve the doc's folder | ✅ |
| Detects that `marks` stopped | ✅ (sidecar deleted → load error) | ✅ (connection closes) | ❌ |
| Browser risk | `file://` script loading (see risks) | Chrome Local Network Access prompts | none |

B is the usual way to do this, and it's the right choice if `marks` ever needs a server for something else. For now it would mean serving the markdown folder over HTTP (an `http://` page can't load `file://` images), choosing a port, and dropping the "no server" line from the README. A gives almost the same experience with much less code.

### Go side

**Flag parsing** in [marks.go](../../marks.go): switch from the `len(os.Args) != 2` check to the `flag` package:

```go
watch := flag.Bool("w", false, "watch the file and live-reload the browser on changes")
flag.BoolVar(watch, "watch", false, "same as -w")
flag.Parse()
if flag.NArg() != 1 { usage() }
```

**Change detection: `os.Stat` polling, not fsnotify.**

```go
func watchFile(ctx context.Context, path string, every time.Duration, changed func()) {
	last := stamp(path) // mtime + size
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if s := stamp(path); s != last && s.ok {
				last = s
				changed()
			}
		}
	}
}
```

- It needs no new dependency, and it works the same on macOS, Linux and Windows.
- It handles **atomic saves** (vim, JetBrains, and VS Code in some setups write a new file and rename it over the old one). A naive fsnotify watch on the file itself stops firing after the first rename. You'd have to watch the folder and filter by name.
- Polling every 250 ms costs almost nothing.
- **Debounce:** after a change, wait until the stamp stays the same for about 100 ms before rendering, so a partly written file doesn't get rendered.
- If the file disappears in the middle of a save, keep the last good render and keep polling.

**Atomic writes.** Write both the HTML and the sidecar to a temp name in the same folder, then `os.Rename` it over the real name. That way the browser never reads a half-written file.

**Lifecycle.**

- Print `watching notes.md (Ctrl+C to stop)` to stderr, plus one line for each re-render (`rendered in 12 ms`).
- Catch `SIGINT`/`SIGTERM` with `signal.NotifyContext`, then delete the sidecar and the temp HTML and exit 0.
- Deleting the sidecar is also how the tab learns that watching stopped.

**Template data.** Add two fields to `page` in [render.go](../../render.go), filled only in watch mode:

```go
LiveURL     template.URL // file:///…/marks-XXXX.live.js
LiveVersion int
```

`dirURL` already builds `file://` URLs correctly on Windows. Pull a `fileURL(path)` helper out of it.

### Page side

[page.html](../../static/page.html) adds the URL and version as data attributes, so the template needs no extra script:

```html
<body{{if .LiveURL}} data-live="{{.LiveURL}}" data-live-version="{{.LiveVersion}}"{{end}}>
```

New block at the end of [marks.js](../../static/marks.js):

```js
// Live reload (marks -w): poll a sidecar script written next to this page.
const live = document.body.dataset.live;
if (live) {
  const key = "marks-scroll:" + location.pathname;
  const mine = Number(document.body.dataset.liveVersion);

  const saved = sessionStorage.getItem(key);
  if (saved !== null) {
    sessionStorage.removeItem(key);
    scrollTo(0, Number(saved));
  }

  window.__marksLive = (v) => {
    if (v === mine) return;
    sessionStorage.setItem(key, String(scrollY));
    location.reload();
  };

  const poll = () => {
    const s = document.createElement("script");
    s.src = live + "?t=" + Date.now(); // absolute URL, so <base> doesn't affect it
    s.onload = () => s.remove();
    s.onerror = () => { s.remove(); document.body.classList.add("live-stopped"); };
    document.head.append(s);
  };
  setInterval(poll, 500);
}
```

- **Live badge.** A small "● Live" pill in the top bar, next to the reading time. It turns to "Stopped" (grey) when `live-stopped` is set. Polling continues, so if `marks -w` starts again on the same file, the badge recovers.
- **Scroll and Mermaid.** Diagrams render asynchronously and change the page height. Restore the scroll position once at load and again after the Mermaid module finishes. That means one extra `scrollTo` at the end of the Mermaid script, guarded by the same saved value.
- **Background tabs.** Browsers slow timers in background tabs to about once a second. That's fine, because the reload happens as soon as you switch back.

---

## Risks and things to check in a spike

> [!WARNING]
> The whole design depends on a `file://` page being allowed to load a `<script src="file:///…">` from the temp folder, again and again, without caching. Check this in all three browsers before building the rest.

| Risk | Mitigation |
|---|---|
| Safari limits `file://` subresource access more than Chrome or Firefox do | Test on macOS Safari first. If it blocks the load, fall back to option B in Safari only, or document that Safari is unsupported for `-w`. |
| The browser caches the sidecar despite `?t=` | Unlikely for `file://`, but check. Fallback: write the sidecar under a new name each time (`live-N.js`) and keep a fixed `live.js` that points to the current one. |
| Reloading flickers on large documents | Phase 2: patch in place. The sidecar sends the new `<article>` and TOC HTML, and the page swaps them without a full reload (needs `marks.js` init split into a re-runnable function). |
| Edits to images used by the doc don't trigger a reload | Out of scope for v1. Later, also stat local `<img src>` targets collected during rendering. |

---

## Plan

- [ ] **Spike (½ day):** a static HTML file and a shell loop that rewrites `live.js`. Confirm reload in Chrome, Firefox and Safari.
- [ ] `flag` parsing with `-w` / `--watch`, and usage text
- [ ] `watchFile` with stat polling and debounce, plus unit test (write to file → callback fires once; atomic rename → still fires)
- [ ] Atomic write helper for HTML and sidecar
- [ ] `LiveURL` / `LiveVersion` in `page`, plus `page.html` data attributes. Test: plain mode output has no `data-live`
- [ ] Polling, scroll restore and Live badge in `marks.js` / `marks.css`
- [ ] Signal handling and temp-file cleanup
- [ ] Manual check with vim (atomic save), VS Code, and `echo >> file.md`
- [ ] README: document `-w` in Usage, merge the two roadmap items, and add "No local server required (even in watch mode)"

## Open questions

1. **Flag name:** `-w` / `--watch` (proposed), or make watching the default and add `--once`?
2. **Phase 1 scope:** is a full reload with scroll restore good enough, or should in-place patching ship from the start?
3. **Multiple files:** should `marks -w a.md b.md` watch several files in one process? That's left out of this proposal.
