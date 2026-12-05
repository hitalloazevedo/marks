package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestNoLiveReloadByDefault(t *testing.T) {
	html := render(t, "# Plan\n")
	assertNotContains(t, html, "data-live=", `class="live-badge"`)
}

func TestLiveReloadAttributes(t *testing.T) {
	out, err := renderHTML([]byte("# Plan\n"), "/tmp/docs/plan.md", &liveInfo{URL: "file:///tmp/marks-1.live.js", Version: 3, PollMs: 100})
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, string(out),
		`data-live="file:///tmp/marks-1.live.js"`,
		`data-live-version="3"`,
		`data-live-poll="100"`,
		`class="live-badge"`,
	)
}

func TestPreviewWritesSidecarVersions(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "doc.md")
	write(t, src, "# One\n")
	p := &preview{src: src, html: filepath.Join(dir, "out.html"), live: filepath.Join(dir, "out.live.js"), pollMs: 100}

	for i, title := range []string{"One", "Two"} {
		write(t, src, "# "+title+"\n")
		if err := p.render(); err != nil {
			t.Fatal(err)
		}
		html, _ := os.ReadFile(p.html)
		assertContains(t, string(html), "<title>"+title+"</title>", `data-live-version="`+string(rune('1'+i))+`"`)
		side, _ := os.ReadFile(p.live)
		if want := "__marksLive(" + string(rune('1'+i)) + ");\n"; string(side) != want {
			t.Errorf("sidecar = %q, want %q", side, want)
		}
	}

	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.Contains(e.Name(), ".tmp") {
			t.Errorf("leftover temp file %s", e.Name())
		}
	}
}

func TestPreviewWithoutWatchHasNoSidecar(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "doc.md")
	write(t, src, "# One\n")
	p := &preview{src: src, html: filepath.Join(dir, "out.html")}
	if err := p.render(); err != nil {
		t.Fatal(err)
	}
	html, _ := os.ReadFile(p.html)
	assertNotContains(t, string(html), "data-live=")
}

func TestWatchFile(t *testing.T) {
	const every = 10 * time.Millisecond
	dir := t.TempDir()
	path := filepath.Join(dir, "doc.md")
	write(t, path, "one")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var calls atomic.Int32
	go watchFile(ctx, path, every, func() { calls.Add(1) })

	expect := func(want int32, what string) {
		t.Helper()
		deadline := time.Now().Add(time.Second)
		for calls.Load() < want && time.Now().Before(deadline) {
			time.Sleep(every)
		}
		time.Sleep(5 * every) // and no extra calls after it
		if got := calls.Load(); got != want {
			t.Fatalf("after %s: %d calls, want %d", what, got, want)
		}
	}

	expect(0, "start")

	write(t, path, "one two")
	expect(1, "in-place write")

	// Editors like vim save by writing a new file and renaming it over the old one.
	tmp := filepath.Join(dir, "doc.md.swp")
	write(t, tmp, "one two three")
	if err := os.Rename(tmp, path); err != nil {
		t.Fatal(err)
	}
	expect(2, "atomic rename")

	os.Remove(path)
	expect(2, "delete")

	write(t, path, "back again")
	expect(3, "recreate")
}

func write(t *testing.T, path, s string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}
