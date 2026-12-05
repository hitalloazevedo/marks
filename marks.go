package main

import (
	"bytes"
	"context"
	_ "embed"
	"flag"
	"fmt"
	"html/template"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/pkg/browser"
)

//go:embed static/github-markdown.css
var githubCSS string

//go:embed static/marks.css
var marksCSS string

//go:embed static/marks.js
var marksJS string

//go:embed static/page.html
var pageHTML string

var pageTemplate = template.Must(template.New("page").Parse(pageHTML))

// pollInterval is how often watch mode checks the markdown file, and how often
// the open page checks for a new render.
const pollInterval = 100 * time.Millisecond

const usage = `usage: marks [-w] <file.md>

  -w, --watch   keep running and live-reload the browser when the file changes
`

func main() {
	var watch bool
	flag.BoolVar(&watch, "w", false, "")
	flag.BoolVar(&watch, "watch", false, "")
	flag.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}

	path, err := filepath.Abs(flag.Arg(0))
	if err != nil {
		fatal(err)
	}

	tmp, err := os.CreateTemp("", "marks-*.html")
	if err != nil {
		fatal(err)
	}
	tmp.Close()

	p := &preview{src: path, html: tmp.Name(), pollMs: int(pollInterval / time.Millisecond)}
	if watch {
		p.live = strings.TrimSuffix(p.html, ".html") + ".live.js"
	}

	if err := p.render(); err != nil {
		os.Remove(p.html)
		fatal(err)
	}
	if err := browser.OpenFile(p.html); err != nil {
		fatal(err)
	}
	if !watch {
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	fmt.Fprintf(os.Stderr, "marks: watching %s (Ctrl+C to stop)\n", flag.Arg(0))
	watchFile(ctx, path, pollInterval, func() {
		start := time.Now()
		if err := p.render(); err != nil {
			fmt.Fprintln(os.Stderr, "marks:", err)
			return
		}
		fmt.Fprintf(os.Stderr, "marks: re-rendered in %s\n", time.Since(start).Round(time.Millisecond))
	})

	// Removing the sidecar is what tells the open page that watching stopped.
	os.Remove(p.live)
	os.Remove(p.html)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "marks:", err)
	os.Exit(1)
}

// preview is one markdown file rendered to a temp HTML file. In watch mode it
// also has a sidecar script that the page loads repeatedly to learn the
// current render version (a file:// page may load scripts but not fetch files).
type preview struct {
	src     string // markdown file
	html    string // rendered page
	live    string // sidecar script; empty unless watching
	version int
	pollMs  int
}

func (p *preview) render() error {
	md, err := os.ReadFile(p.src)
	if err != nil {
		return err
	}

	var live *liveInfo
	if p.live != "" {
		p.version++
		live = &liveInfo{URL: fileURL(p.live), Version: p.version, PollMs: p.pollMs}
	}

	html, err := renderHTML(md, p.src, live)
	if err != nil {
		return err
	}
	// The page first, then the version: a page that sees a new version must find the new page.
	if err := writeAtomic(p.html, html); err != nil {
		return err
	}
	if live != nil {
		return writeAtomic(p.live, fmt.Appendf(nil, "__marksLive(%d);\n", p.version))
	}
	return nil
}

// writeAtomic replaces path in one step, so the browser never reads a half-written file.
func writeAtomic(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp*")
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(f.Name())
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(f.Name())
		return err
	}
	if err := os.Rename(f.Name(), path); err != nil {
		os.Remove(f.Name())
		return err
	}
	return nil
}

type fileStamp struct {
	mod  time.Time
	size int64
}

func stampOf(path string) (fileStamp, bool) {
	fi, err := os.Stat(path)
	if err != nil {
		return fileStamp{}, false
	}
	return fileStamp{fi.ModTime(), fi.Size()}, true
}

// watchFile calls changed after path changes, until ctx is done. It polls the
// file's mtime and size rather than using OS events, which also covers editors
// that save by writing a new file and renaming it over the old one. A change
// is reported once the file has stayed the same for one interval, so a save
// in progress isn't rendered half-written. While the file is missing (mid-save
// or deleted) nothing is reported.
func watchFile(ctx context.Context, path string, every time.Duration, changed func()) {
	last, _ := stampOf(path)
	pending := false

	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		cur, ok := stampOf(path)
		switch {
		case !ok:
		case cur != last:
			last, pending = cur, true
		case pending:
			pending = false
			changed()
		}
	}
}

func renderHTML(md []byte, path string, live *liveInfo) ([]byte, error) {
	p, err := buildPage(md, path)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	err = pageTemplate.Execute(&buf, struct {
		*page
		Live *liveInfo
		CSS  template.CSS
		JS   template.JS
	}{p, live, template.CSS(githubCSS + "\n" + codeCSS() + "\n" + marksCSS), template.JS(marksJS)})
	return buf.Bytes(), err
}

// liveInfo tells the page where its sidecar script is and which render it shows.
type liveInfo struct {
	URL     string
	Version int
	PollMs  int
}
