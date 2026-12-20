package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zakijss/minideck/ui"
)

// A missing settings.json keeps today's behaviour, and the settings save
// and load back.
func TestSettingsFile(t *testing.T) {
	dir := t.TempDir()
	if s := loadSettings(dir); s.OpenLast {
		t.Fatal("opens the last page by default")
	}
	if err := saveSettings(dir, Settings{OpenLast: true}); err != nil {
		t.Fatal(err)
	}
	if s := loadSettings(dir); !s.OpenLast {
		t.Fatal("open_last didn't load back")
	}
	os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{`), 0o644)
	if s := loadSettings(dir); s.OpenLast {
		t.Fatal("a broken file isn't the defaults")
	}
}

// testDocs is a Docs with two pages in its file list, neither saved. It
// is offline, so nothing downloads in the background.
func testDocs(t *testing.T) *Docs {
	d := NewDocs(t.TempDir(), nil)
	d.tree.Entries = []Entry{{Path: "index.md", SHA: "a"}, {Path: "faq.md", SHA: "b"}}
	d.rebuild()
	d.status = statusOffline
	return d
}

// Start on Last page opens the page last read, if it is still in the docs.
func TestStartPage(t *testing.T) {
	a := &app{d: testDocs(t), st: State{Last: "faq.md"}}
	if p := a.startPage(); p != "" {
		t.Errorf("home by default, got %q", p)
	}
	a.cfg.OpenLast = true
	if p := a.startPage(); p != "faq.md" {
		t.Errorf("last page: got %q", p)
	}
	a.st.Last = "gone.md"
	if p := a.startPage(); p != "" {
		t.Errorf("a page no longer in the docs: got %q", p)
	}
	a.st.Last = ""
	if p := a.startPage(); p != "" {
		t.Errorf("nothing read yet: got %q", p)
	}
}

// Clearing deletes the saved pages but keeps their titles.
func TestClearSaved(t *testing.T) {
	d := testDocs(t)
	d.cache.Put(cacheKey("faq.md"), []byte("b\n# FAQ\n\nText."))
	d.learn("faq.md", "# FAQ\n\nText.", "b")
	if saved, _ := d.Saved(); saved != 1 || d.SavedSize() == 0 {
		t.Fatalf("before: %d saved, %d bytes", saved, d.SavedSize())
	}
	d.ClearSaved()
	if saved, total := d.Saved(); saved != 0 || total != 2 {
		t.Errorf("after: %d of %d saved", saved, total)
	}
	if n := d.SavedSize(); n != 0 {
		t.Errorf("%d bytes left", n)
	}
	if _, _, ok := d.Cached("faq.md"); ok {
		t.Error("page still on the card")
	}
	if got := d.Title("faq.md"); got != "FAQ" {
		t.Errorf("title %q", got)
	}
	var meta map[string]Meta
	b, _ := os.ReadFile(filepath.Join(d.dir, "meta.json"))
	if err := json.Unmarshal(b, &meta); err != nil || meta["faq.md"].Ver != "" || meta["faq.md"].Title != "FAQ" {
		t.Errorf("meta.json: %v %+v", err, meta)
	}
}

func TestFormatSize(t *testing.T) {
	for n, want := range map[int64]string{0: "0 KB", 1: "1 KB", 640 << 10: "640 KB", 1468006: "1.4 MB"} {
		if got := formatSize(n); got != want {
			t.Errorf("%d: %q, want %q", n, got, want)
		}
	}
}

// START opens Settings from the home list: RIGHT changes the start page,
// which is saved at once, and A on Clear saved pages clears them once
// confirmed.
func TestStartOpensSettings(t *testing.T) {
	scr, _ := lookScreen(t)
	d := testDocs(t)
	d.cache.Put(cacheKey("faq.md"), []byte("b\nText."))
	d.learn("faq.md", "# FAQ\n\nText.", "b")
	dir := t.TempDir()
	a := &app{scr: scr, d: d, dir: dir, poke: make(chan struct{}, 1), st: State{Tops: map[string]int{}},
		input: presses(ui.Start, ui.Right, ui.Down, ui.A, ui.A, ui.B, ui.B)}
	a.home()
	if !a.cfg.OpenLast || !loadSettings(dir).OpenLast {
		t.Errorf("start page not changed and saved: %+v", a.cfg)
	}
	if saved, _ := d.Saved(); saved != 0 {
		t.Errorf("%d pages still saved", saved)
	}
	items := settingsItems(a.cfg, 0, 2, 0)
	if items[0].Detail != "Last page" || items[1].Sub != "No pages are on the card" || items[2].Label != "About" || items[3].Label != "Appearance" {
		t.Errorf("rows: %+v", items)
	}
}

// TestScreens draws the home list and Settings to PNG files for review. It
// runs only with MINIDECK_GALLERY=DIR set.
func TestScreens(t *testing.T) {
	dir := os.Getenv("MINIDECK_GALLERY")
	if dir == "" {
		t.Skip("set MINIDECK_GALLERY=DIR to draw the screens")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	d := testDocs(t)
	d.cache.Put(cacheKey("faq.md"), []byte("b\n# FAQ\n\nText."))
	d.learn("faq.md", "# FAQ\n\nText.", "b")
	closed := make(chan ui.Event)
	close(closed)
	shot := func(name string, draw func(*app)) {
		t.Setenv("MINIDECK_UI_PNG", filepath.Join(dir, "guide-"+name+".png"))
		scr, err := ui.Open()
		if err != nil {
			t.Fatal(err)
		}
		draw(&app{scr: scr, input: closed, d: d, dir: t.TempDir(), poke: make(chan struct{}, 1),
			st: State{Last: "faq.md", Tops: map[string]int{}}, cfg: Settings{OpenLast: true}})
	}
	shot("home", (*app).home)
	shot("home-recent", func(a *app) {
		a.st.Recent = []string{"faq.md", "index.md"}
		a.home()
	})
	shot("recent", func(a *app) {
		a.st.Recent = []string{"faq.md", "index.md"}
		a.recent()
	})
	shot("settings", (*app).settings)
	shot("page", func(a *app) {
		pg := Layout(Parse("# FAQ\n\nText.\n\n## Wi-Fi\n\n[Install](/install.md) first.\n\n## Saves\n\nMore."), textW)
		pg.Path = "faq.md"
		a.drawPage(pg, 0)
	})
}

// The place on a page is written at most every 20 s, and a place left
// unwritten by the last scroll is written by a later frame.
func TestKeepPlace(t *testing.T) {
	dir := t.TempDir()
	a := &app{dir: dir, st: State{Tops: map[string]int{}}, savedAt: time.Now()}
	a.keepPlace("faq.md", 3)
	if _, err := os.Stat(filepath.Join(dir, "state.json")); err == nil {
		t.Fatal("written within 20 s of the last write")
	}
	a.savedAt = time.Now().Add(-21 * time.Second)
	a.keepPlace("faq.md", 3) // a redraw, nothing moved
	b, err := os.ReadFile(filepath.Join(dir, "state.json"))
	if err != nil || !strings.Contains(string(b), `"faq.md":3`) {
		t.Fatalf("not written after 20 s: %s %v", b, err)
	}
	if a.dirty {
		t.Error("still marked unsaved")
	}
}

// START on a page bookmarks it where it is, the list jumps back there
// from the page and from home, and the same row removes it.
func TestBookmarks(t *testing.T) {
	scr, _ := lookScreen(t)
	d := testDocs(t)
	body := "# FAQ\n\n" + strings.Repeat("A line of text to scroll past.\n\n", 80)
	d.cache.Put(cacheKey("faq.md"), []byte("b\n"+body))
	d.learn("faq.md", body, "b")
	dir := t.TempDir()
	a := &app{scr: scr, d: d, dir: dir, poke: make(chan struct{}, 1), viewH: 320, st: State{Tops: map[string]int{}}}

	// scroll down, bookmark, go to the top, jump to the bookmark
	a.input = presses(ui.Down, ui.Down, ui.Start, ui.A, ui.L2, ui.Start, ui.Down, ui.A, ui.B)
	a.read("faq.md", "")
	if len(a.st.Marks) != 1 || a.st.Marks[0].Path != "faq.md" || a.st.Marks[0].Top == 0 {
		t.Fatalf("marks %+v", a.st.Marks)
	}
	at := a.st.Marks[0].Top
	if a.st.Tops["faq.md"] != at {
		t.Errorf("jumped to line %d, bookmark at %d", a.st.Tops["faq.md"], at)
	}
	var saved State
	if b, err := os.ReadFile(filepath.Join(dir, "state.json")); err != nil || json.Unmarshal(b, &saved) != nil || len(saved.Marks) != 1 {
		t.Fatalf("bookmark not saved: %+v %v", saved, err)
	}

	// from home: Continue reading, then Bookmarks
	a.st.Tops["faq.md"] = 0
	a.input = presses(ui.Down, ui.A, ui.A, ui.B, ui.B)
	a.home()
	if a.st.Tops["faq.md"] != at {
		t.Errorf("from home: line %d, bookmark at %d", a.st.Tops["faq.md"], at)
	}

	// the first row now removes it
	a.input = presses(ui.Start, ui.A, ui.B)
	a.read("faq.md", "")
	if len(a.st.Marks) != 0 {
		t.Errorf("not removed: %+v", a.st.Marks)
	}
}

// Pages read are listed newest first, once each, at most maxRecent, and
// Recently read on Home opens one where it was left.
func TestRecent(t *testing.T) {
	var r []string
	for i := range maxRecent + 3 {
		r = pushRecent(r, fmt.Sprintf("p%d.md", i))
	}
	r = pushRecent(r, "p5.md")
	if len(r) != maxRecent || r[0] != "p5.md" || r[1] != fmt.Sprintf("p%d.md", maxRecent+2) || slices.Index(r[1:], "p5.md") >= 0 {
		t.Errorf("recent: %v", r)
	}

	scr, _ := lookScreen(t)
	d := testDocs(t)
	for _, p := range []string{"index.md", "faq.md"} {
		body := "# " + p + "\n\n" + strings.Repeat("A line of text to scroll past.\n\n", 80)
		d.cache.Put(cacheKey(p), []byte(d.sha(p)+"\n"+body))
		d.learn(p, body, d.sha(p))
	}
	a := &app{scr: scr, d: d, dir: t.TempDir(), poke: make(chan struct{}, 1), viewH: 320, st: State{Tops: map[string]int{}}}
	a.input = presses(ui.Down, ui.Down, ui.B)
	a.read("faq.md", "")
	a.input = presses(ui.B)
	a.read("index.md", "")
	a.st.Recent = append(a.st.Recent, "gone.md") // no longer in the docs
	if got := a.recentPages(); !slices.Equal(got, []string{"index.md", "faq.md"}) {
		t.Fatalf("recent pages %v", got)
	}
	at := a.st.Tops["faq.md"]
	if at == 0 {
		t.Fatal("faq.md not scrolled")
	}
	// Home: Continue reading, Recently read; its second row is faq.md
	a.input = presses(ui.Down, ui.A, ui.Down, ui.A, ui.B, ui.B)
	a.home()
	if a.st.Last != "faq.md" || a.st.Tops["faq.md"] != at || a.st.Recent[0] != "faq.md" {
		t.Errorf("opened %q at %d (left at %d), recent %v", a.st.Last, a.st.Tops["faq.md"], at, a.st.Recent)
	}
}
