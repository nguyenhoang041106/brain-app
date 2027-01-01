package main

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// testApp is an app with its own empty folders, that opens nothing on this computer.
func testApp(t *testing.T) *app {
	t.Helper()
	home := t.TempDir()
	a := newApp(openStore(filepath.Join(t.TempDir(), "data")), Places{home, filepath.Join(home, "Documents"), filepath.Join(home, "Downloads")}, Kit{})
	a.openFile = func(string) error { return nil }
	a.launch = func(string, []string, string) error { return nil }
	a.findPython = func() string { return "" }
	return a
}

// kitWith makes a folder like the one of the installer, with these tools in it.
func kitWith(t *testing.T, ids ...string) Kit {
	t.Helper()
	k := Kit{t.TempDir()}
	for _, tool := range loadCatalog().Tools {
		if slices.Contains(ids, tool.ID) {
			if tool.Kind == "installer" {
				write(t, k.Folder, "Installer/"+installerProgram, "x")
			} else {
				write(t, k.Folder, "Programs/"+tool.Name+"/"+tool.File+" ", "x") // the folder
				os.Remove(k.path("Programs", tool.Name, tool.File+" "))
				if tool.File != "" {
					write(t, k.Folder, "Programs/"+tool.Name+"/"+tool.File, "x")
				}
			}
		}
	}
	return k
}

func (c client) post(target string, body any) (int, string) {
	c.t.Helper()
	b, _ := json.Marshal(body)
	r := httptest.NewRequest("POST", "http://127.0.0.1:5000"+target, strings.NewReader(string(b)))
	r.Header.Set("X-Explorer", "1")
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	return w.Code, w.Body.String()
}

func TestEveryToolIsDescribedInBothLanguages(t *testing.T) {
	c := loadCatalog()
	groups, ids := map[string]bool{}, map[string]bool{}
	for _, g := range c.Groups {
		groups[g.ID] = g.EN != "" && g.VI != ""
	}
	for _, tool := range c.Tools {
		if ids[tool.ID] || !groups[tool.Group] || tool.Name == "" || len(tool.Find) < 8 {
			t.Errorf("%s is not complete", tool.ID)
		}
		ids[tool.ID] = true
		for _, l := range []string{"en", "vi"} {
			if tool.Want[l] == "" || tool.Does[l] == "" || tool.Button[l] == "" || tool.Kind == "say" && (tool.Say[l] == "" || tool.First[l] == "") || tool.Kind == "launch" && tool.First[l] == "" {
				t.Errorf("%s misses words in %s", tool.ID, l)
			}
			if utf8.RuneCountInString(tool.Does[l]) > 130 {
				t.Errorf("%s: more than one line in %s", tool.ID, l)
			}
		}
		if (tool.Kind == "inside") != (tool.Go != "") || tool.Kind == "launch" && tool.File == "" {
			t.Errorf("%s has nothing to open", tool.ID)
		}
	}
}

func TestAToolIsFoundWithMistakesAndWithoutAccents(t *testing.T) {
	m := NewMatcher(loadCatalog().Tools, nil)
	for said, want := range map[string]string{
		"do i have a resitor": "parts", "how many capcitors": "parts", "undo waht claude did": "guard", "tim ghi chu": "search",
		"linh kien de dau": "parts", "KHÔI PHỤC VAULT": "installer", "Command centre": "centre", "money cockpit": "money", "deadlnie this week": "centre",
		"phong van toi": "understudy", "import my chatgpt chats!!!": "importer", "quyết  định\tlớn": "panel",
	} {
		if got := m.Find(said); got[0].ID != want || got[0].Score < fits {
			t.Errorf("%q: %v", said, got[:3])
		}
	}
	for _, said := range []string{"", "   ", "?", "xyzzy plugh", "😀", "the of and", "\xff\xfe", strings.Repeat("a b ", 5000)} {
		if got := m.Find(said); got[0].Score >= fits {
			t.Errorf("%.20q should fit nothing: %v", said, got[0])
		}
	}
}

func TestEveryToolFindsItselfByItsOwnExamples(t *testing.T) {
	c := loadCatalog()
	m := NewMatcher(c.Tools, nil)
	for _, tool := range c.Tools {
		for _, f := range append([]string{tool.Name, tool.Want["en"], tool.Want["vi"]}, tool.Find...) {
			if got := m.Find(f); got[0].ID != tool.ID {
				t.Errorf("%s: %q finds %v", tool.ID, f, got[:2])
			}
		}
	}
}

func TestItLearnsTheWordsThatWereUsed(t *testing.T) {
	a := testApp(t)
	a.kit = kitWith(t, "money", "parts")
	a.findPython = func() string { return "pythonw" }
	c := client{t, NewServer("127.0.0.1:5000", a, nil)}
	top := func(q string) string {
		var got struct{ Tools, Maybe []Match }
		c.do("GET", "/api/ask?q="+url.QueryEscape(q), "", &got)
		if len(got.Tools) == 0 {
			return ""
		}
		return got.Tools[0].ID
	}
	if got := top("sổ heo đất"); got != "" {
		t.Fatalf("known before: %s", got)
	}
	if code, said := c.post("/api/start", map[string]string{"ID": "money", "Said": "sổ  heo đất"}); code != 200 {
		t.Fatal(said)
	}
	for _, q := range []string{"sổ heo đất", "so heo dat", "mở sổ heo đất"} {
		if got := top(q); got != "money" {
			t.Errorf("%q finds %q", q, got)
		}
	}
	c.post("/api/start", map[string]string{"ID": "parts", "Said": "Sổ heo đất"}) // he changed his mind
	if got := top("sổ heo đất"); got != "parts" {
		t.Errorf("the newest choice does not count: %q", got)
	}
	for i := range mostPicks + 50 {
		a.learn(fmt.Sprintf("word%d", i), "money")
	}
	if n := len(openStore(a.store.folder).get().Picks); n != mostPicks {
		t.Errorf("%d sentences kept", n)
	}
}

func TestEveryToolOpensTheRightThing(t *testing.T) {
	a := testApp(t)
	var ids []string
	for _, tool := range a.catalog.Tools {
		ids = append(ids, tool.ID)
	}
	a.kit = kitWith(t, ids...)
	a.findPython = func() string { return "pythonw" }
	var did []string
	a.openFile = func(p string) error { did = append(did, "file "+p); return nil }
	a.launch = func(p string, args []string, folder string) error {
		did = append(did, "run "+p+" "+strings.Join(args, " ")+" in "+folder)
		return nil
	}
	c := client{t, NewServer("127.0.0.1:5000", a, nil)}
	for _, tool := range a.catalog.Tools {
		did = nil
		if code, said := c.post("/api/start", map[string]string{"ID": tool.ID}); code != 200 {
			t.Errorf("%s: %s", tool.ID, said)
		}
		folder := a.kit.path("Programs", tool.Name)
		file, want := filepath.Join(folder, tool.File), ""
		switch {
		case tool.Kind == "installer":
			want = "run " + a.kit.installer() + "  in " + a.kit.path("Installer")
		case tool.Kind != "launch":
		case tool.Python:
			want = "run pythonw -B " + a.store.path("start.pyw") + " " + file + " in " + folder
		case strings.HasSuffix(tool.File, ".exe"):
			want = "run " + file + "  in " + folder
		default:
			want = "file " + file
		}
		if got := strings.Join(did, "|"); got != want {
			t.Errorf("%s: %q, want %q", tool.ID, got, want)
		}
	}
}

func TestToolsThatAreNotThereAreSaidToBeMissing(t *testing.T) {
	a := testApp(t)
	a.kit = kitWith(t, "money", "guard")
	c := client{t, NewServer("127.0.0.1:5000", a, nil)}
	var st State
	c.do("GET", "/api/state", "", &st)
	got := map[string]string{}
	for _, s := range st.Tools {
		got[s.ID] = s.State
	}
	want := map[string]string{"centre": "missing", "money": "ready", "search": "ready", "map": "ready", "freshness": "missing", "guard": "python", "importer": "missing", "panel": "missing",
		"simulator": "missing", "understudy": "missing", "desk": "missing", "parts": "missing", "book": "missing", "lab": "missing", "installer": "missing"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%v", got)
	}
	for id, why := range map[string]string{"parts": errGone.Error(), "guard": errPython.Error(), "nonsense": errGone.Error()} {
		if code, said := c.post("/api/start", map[string]string{"ID": id, "Said": "abc"}); code != 400 || !strings.Contains(said, why) {
			t.Errorf("%s: %d %s", id, code, said)
		}
	}
	if len(a.store.get().Picks) != 0 {
		t.Error("it learned from a tool that did not open")
	}
}

func TestTheFolderOfTheInstallerIsFound(t *testing.T) {
	home := t.TempDir()
	places := Places{home, filepath.Join(home, "Documents"), ""}
	if k := findKit("", places); k.Folder != "" {
		t.Error(k)
	}
	write(t, home, "Documents/Second Brain tools 3/Installer/state.json", `{"Version":"1.0.0","Vault":"`+filepath.ToSlash(filepath.Join(home, "v"))+`"}`)
	k := findKit("", places)
	if k.Folder != filepath.Join(places.Documents, "Second Brain tools 3") || k.vault() != filepath.ToSlash(filepath.Join(home, "v")) {
		t.Error(k, k.vault())
	}
	other := t.TempDir()
	write(t, other, "Programs/Money cockpit/Money cockpit.html", "x") // unpacked by hand, without the installer
	write(t, other, "Programs/Brain app/Brain app.exe", "x")
	if k := findKit(filepath.Join(other, "Programs", "Brain app"), places); k.Folder != other {
		t.Error("the tools beside the app come first:", k)
	}
	write(t, home, "v/a.md", "x")
	a := testApp(t)
	a.kit = k
	a.begin()
	if a.vaultFolder() != filepath.Join(home, "v") {
		t.Errorf("the folder of the installer was not opened: %q", a.vaultFolder())
	}
}

func TestTheAppNeverWritesAmongTheNotes(t *testing.T) {
	d := t.TempDir()
	write(t, d, "notes/a.md", "x")
	for _, data := range []string{"notes/data", "notes/tools/Brain app/data"} {
		a := testApp(t)
		a.store = openStore(filepath.Join(d, data))
		before := snapshot(t, d)
		c := client{t, NewServer("127.0.0.1:5000", a, nil)}
		if code := c.open(filepath.Join(d, "notes")); code != 400 {
			t.Errorf("%s: %d", data, code)
		}
		if after := snapshot(t, d); !reflect.DeepEqual(before, after) {
			t.Errorf("%s: something was written", data)
		}
	}
	a := testApp(t) // the other way round: the notes inside the folder of the app
	a.store = openStore(d)
	if a.open(filepath.Join(d, "notes")) == nil {
		t.Error("notes inside the folder of the app were opened")
	}
	a.store.settings.Vault = filepath.Join(d, "notes")
	if a.store.write("x", nil) == nil {
		t.Error("the store wrote around the notes")
	}
}

func TestSettingsSurvive(t *testing.T) {
	d, v := filepath.Join(t.TempDir(), "data"), t.TempDir()
	write(t, v, "a.md", "x")
	a := testApp(t)
	a.store = openStore(d)
	c := client{t, NewServer("127.0.0.1:5000", a, nil)}
	c.open(v)
	c.post("/api/lang", map[string]string{"Lang": "vi"})
	first := time.Date(2026, 10, 30, 9, 0, 0, 0, time.Local)
	a.arrive(first)
	if a.away != -1 {
		t.Error("the first time is not an absence")
	}
	b := testApp(t)
	b.store = openStore(d)
	b.begin()
	b.arrive(first.Add(63 * day))
	if b.vaultFolder() != v || b.store.get().Lang != "vi" || b.away != 63 {
		t.Error(b.vaultFolder(), b.store.get(), b.away)
	}
	os.WriteFile(filepath.Join(d, "settings.json"), []byte("{half"), 0o644)
	s := openStore(d)
	if s.get().Vault != "" || !isFile(filepath.Join(d, "settings damaged.json")) {
		t.Error("damaged settings were not put aside")
	}
	if err := s.change(func(s *Settings) { s.Lang = "en" }); err != nil || openStore(d).get().Lang != "en" {
		t.Error("no new settings after damage", err)
	}
}

func TestHisOwnToolsAreFoundAndOpened(t *testing.T) {
	a := testApp(t)
	var did string
	a.openFile = func(p string) error { did = p; return nil }
	c := client{t, NewServer("127.0.0.1:5000", a, nil)}
	file := filepath.Join(t.TempDir(), "hanoi.html")
	os.WriteFile(file, nil, 0o644)
	if code, said := c.post("/api/mine", Mine{Name: "Hanoi junction", Does: "Traffic at a crossing in the city", Words: []string{"xe máy ngã tư"}, Open: `"` + file + `"`}); code != 200 {
		t.Fatal(said)
	}
	c.post("/api/mine", Mine{Name: "Lint", Does: "Claude tidies the notes", Words: []string{"lint"}, Say: "lint my notes"})
	var got struct{ Tools []Match }
	c.do("GET", "/api/ask?q="+url.QueryEscape("nga tu xe may"), "", &got)
	if len(got.Tools) == 0 || got.Tools[0].ID != "mine:hanoi junction" {
		t.Fatal(got)
	}
	if code, said := c.post("/api/start", map[string]string{"ID": "mine:hanoi junction"}); code != 200 || did != file {
		t.Error(said, did)
	}
	os.Remove(file)
	if code, _ := c.post("/api/start", map[string]string{"ID": "mine:hanoi junction"}); code != 400 {
		t.Error("a file that is gone was opened")
	}
	for _, bad := range []Mine{{Name: "a"}, {Name: "a", Does: "b"}, {Name: "a", Does: "b", Open: "calc.exe"}, {Name: "a", Does: "b", Open: "javascript:alert(1)"}, {Name: "a", Does: "b", Open: "file:///c:/x"}, {Name: "a", Does: "b", Open: "https://x.y", Say: "z"}} {
		if code, _ := c.post("/api/mine", bad); code != 400 {
			t.Errorf("%v was taken", bad)
		}
	}
	c.post("/api/mine/remove", map[string]string{"Name": "hanoi junction"})
	if all, _ := a.tools(); len(all) != len(a.catalog.Tools)+1 {
		t.Error("not removed")
	}
	os.WriteFile(a.store.path("my-tools.json"), []byte("\ufeff[{\"name\":\"Good\",\"does\":\"x\",\"say\":\"y\"},{\"name\":\"Bad\"}]"), 0o644) // as the Windows editor saves it
	all, trouble := a.tools()
	if len(all) != len(a.catalog.Tools)+1 || !strings.Contains(trouble, "Bad") {
		t.Error(len(all), trouble)
	}
	os.WriteFile(a.store.path("my-tools.json"), []byte("[{"), 0o644)
	if code, _ := c.post("/api/mine", Mine{Name: "a", Does: "b", Say: "c"}); code != 400 {
		t.Error("a file that could not be read was written over")
	}
}

func TestPartsAnswerByThemselves(t *testing.T) {
	d := t.TempDir()
	write(t, d, "wiki/parts/Resistor 10k.md", "---\ntags:\n  - part\npart: Resistor 10k\nhave: 25\nplaces:\n  - Box 1\n---\n# Resistor 10k\n")
	write(t, d, "wiki/parts/Resistor 220R.md", "---\ntags:\n  - part\nhave: 4\nplaces:\n  - Box 2\n---\n# Resistor 220R\n")
	write(t, d, "wiki/lab.md", "# Lab\nA resistor of 10k got hot.\n")
	for i := range 30 {
		write(t, d, fmt.Sprintf("n%d.md", i), "# Note\nSomething else, do I have a box here.\n")
	}
	v := open(t, d)
	same := loadCatalog().Same
	for _, q := range []string{"do I have a 10k resistor?", "có điện trở 10k không", "dien tro 10k"} {
		got := v.FindFor(q, same, 8)
		if len(got) != 2 || got[0].Have != "25" || got[0].Places != "Box 1" || got[1].Have != "" {
			t.Errorf("%q: %+v", q, got)
		}
	}
	for _, q := range []string{"", "what do I have", "?!", "zzz"} {
		if got := v.FindFor(q, same, 8); len(got) != 0 {
			t.Errorf("%q: %d notes", q, len(got))
		}
	}
}

func TestHintsSayOnlyWhatWasSeen(t *testing.T) {
	a := testApp(t)
	a.kit = kitWith(t, "guard", "money", "importer")
	a.findPython = func() string { return "pythonw" }
	now := time.Now()
	if got := a.hints(now); len(got) != 0 {
		t.Error(got)
	}
	down := a.places.Downloads
	write(t, down, "other.json", `{"format":"something"}`)
	write(t, down, "broken.json", `{`)
	write(t, down, "plan.json", "\ufeff"+`{"format":"edit-plan","title":"Tidy the log","notes":[{},{},{}]}`)
	write(t, down, "money-summary.json", `{}`)
	old := now.Add(-50 * day)
	os.Chtimes(filepath.Join(down, "money-summary.json"), old, old)
	f, _ := os.Create(filepath.Join(down, "data.zip"))
	z := zip.NewWriter(f)
	w, _ := z.Create("x/conversations.json")
	w.Write([]byte("[]"))
	z.Close()
	f.Close()
	write(t, down, "not a zip.zip", "x")
	got := a.hints(now)
	if len(got) != 3 || got[0].Name != "Tidy the log" || got[0].N != 3 || got[1].Name != "data.zip" || got[2].Days != 50 {
		t.Fatalf("%+v", got)
	}
	c := client{t, NewServer("127.0.0.1:5000", a, nil)}
	c.post("/api/hide", map[string]string{"Key": got[0].Key})
	if left := a.hints(now); len(left) != 2 || left[0].Kind != "export" {
		t.Errorf("%+v", left)
	}
	if left := a.hints(now.Add(30 * day)); len(left) != 1 || left[0].Kind != "money" {
		t.Errorf("an old plan still shows: %+v", left)
	}
}

// The two tools that write pages are played by a small script here. The real ones run in check/.
func TestPagesAreMadeAndKept(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("no Python here")
	}
	a := testApp(t)
	a.kit = kitWith(t, "centre", "freshness")
	a.findPython = func() string { return python }
	d := t.TempDir()
	write(t, d, "a.md", "x")
	c := client{t, NewServer("127.0.0.1:5000", a, nil)}
	c.open(d)
	script := a.kit.path("Programs", "Command centre", "command_centre.py")
	os.WriteFile(script, []byte("import sys,os,time\no=sys.argv[sys.argv.index('--output')+1]\nassert '--no-open' in sys.argv\nopen(os.path.join(o,'Command centre.html'),'w',encoding='utf-8').write('<h1>Ngày '+str(time.time())+'</h1><script>1</script>')\n"), 0o644)
	var p Page
	c.do("GET", "/api/page?id=centre", "", &p)
	if p.Problem != "" || p.File == "" {
		t.Fatalf("%+v", p)
	}
	first := p.Made
	c.do("GET", "/api/page?id=centre", "", &p)
	if !p.Made.Equal(first) {
		t.Error("made again at once")
	}
	r := httptest.NewRequest("GET", "http://127.0.0.1:5000/page/centre", nil)
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	if csp := w.Header().Get("Content-Security-Policy"); w.Code != 200 || !strings.Contains(w.Body.String(), "Ngày") || strings.Contains(csp, "script") {
		t.Error(w.Code, csp, w.Body.String())
	}
	os.WriteFile(script, []byte("import sys\nprint('Không đọc được')\nsys.exit(1)\n"), 0o644)
	c.do("GET", "/api/page?id=centre&new=1", "", &p)
	if !strings.Contains(p.Problem, "Không đọc được") || p.File == "" {
		t.Errorf("the old page and the reason should both be there: %+v", p)
	}
	os.WriteFile(script, []byte("pass"), 0o644)
	os.Chtimes(a.store.path("pages/Command centre.html"), first.Add(-time.Hour), first.Add(-time.Hour))
	c.do("GET", "/api/page?id=centre&new=1", "", &p)
	if p.Problem == "" {
		t.Error("a tool that writes nothing was believed")
	}
	for _, bad := range []string{"/page/other", "/page/..%2fsettings.json"} {
		w := httptest.NewRecorder()
		c.h.ServeHTTP(w, httptest.NewRequest("GET", "http://127.0.0.1:5000"+bad, nil))
		if w.Code == 200 {
			t.Errorf("%s was served", bad)
		}
	}
}

func TestANoteOpensInObsidian(t *testing.T) {
	a := testApp(t)
	var did string
	a.openFile = func(p string) error { did = p; return nil }
	d := t.TempDir()
	write(t, d, "Trạm đo/a & b.md", "x")
	a.open(d)
	if err := a.obsidian("Trạm đo/a & b.md"); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(did)
	if err != nil || u.Scheme != "obsidian" || strings.Contains(did, "+") || u.Query().Get("path") != filepath.Join(d, "Trạm đo", "a & b.md") {
		t.Error(did, err)
	}
	if a.obsidian("../x.md") == nil {
		t.Error("another path was opened")
	}
}

func TestASecondStartFindsTheFirst(t *testing.T) {
	web := httptest.NewUnstartedServer(nil)
	host := web.Listener.Addr().String()
	web.Config.Handler = NewServer(host, testApp(t), nil)
	web.Start()
	if !answers(host) {
		t.Error("the running app was not seen")
	}
	web.Close()
	if answers(host) || answers("") || answers("example.com:80") {
		t.Error("something that is not the app answered")
	}
}

func TestChoosingAPython(t *testing.T) {
	d := t.TempDir()
	for _, n := range []string{"old", "bare", "good"} {
		write(t, d, n+"/pythonw.exe", "x")
	}
	said := map[string]string{"old": "3.9 yes", "bare": "3.12 no", "good": "3.10 yes"}
	got := choosePython([]string{filepath.Join(d, "none"), filepath.Join(d, "old"), filepath.Join(d, "bare"), filepath.Join(d, "good")}, func(p string) (string, error) {
		return said[filepath.Base(filepath.Dir(p))], nil
	})
	if got != filepath.Join(d, "good", "pythonw.exe") {
		t.Error(got)
	}
}
