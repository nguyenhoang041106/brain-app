// Brain app is the one thing to open. It asks what you want to do, finds the
// tool that fits, and shows, searches and maps a folder of markdown notes. It
// never writes into that folder and never uses the internet.
package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	port := flag.Int("port", 0, "port to use on this computer (0 picks a free one)")
	quiet := flag.Bool("no-window", false, "do not open a window")
	data := flag.String("data", "", "folder for the app's own files")
	tools := flag.String("tools", "", "folder with Programs and Installer in it")
	home := flag.String("home", "", "another home folder, for tests")
	flag.Parse()

	own := "."
	if exe, err := os.Executable(); err == nil {
		own = filepath.Dir(exe)
	}
	if *data == "" {
		*data = dataFolder(own)
	}
	store := openStore(*data)
	if !*quiet && answers(store.lastAddress()) { // it is open already, so show that one
		if showWindow("http://"+store.lastAddress()+"/") == nil {
			return
		}
	}
	places := findPlaces()
	if *home != "" {
		places = Places{*home, filepath.Join(*home, "Documents"), filepath.Join(*home, "Downloads")}
	}
	kit := findKit(own, places)
	if *tools != "" {
		kit = Kit{*tools}
	}
	a := newApp(store, places, kit)
	a.begin()
	a.arrive(time.Now())
	go a.python() // looking for it takes a moment

	// 127.0.0.1 can only be reached from this computer.
	l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		fail("Brain app could not start: " + err.Error())
	}
	host := l.Addr().String()
	address := "http://" + host + "/"
	server := NewServer(host, a, suggestions(own, places))
	fmt.Println("Brain app is running at " + address)
	store.running(host)
	if !*quiet {
		server.StopWhenUnused(5*time.Minute, 15*time.Second, func() { os.Exit(0) })
		go func() {
			if err := showWindow(address); err != nil {
				fail("No window could be opened. Open this address in your browser: " + address)
			}
		}()
	}
	fail(http.Serve(l, server).Error())
}

func fail(why string) {
	fmt.Println(why)
	message(why)
	os.Exit(1)
}

// answers says whether a Brain app listens at this address.
func answers(host string) bool {
	if !strings.HasPrefix(host, "127.0.0.1:") {
		return false
	}
	r, err := http.NewRequest("GET", "http://"+host+"/api/hello", nil)
	if err != nil {
		return false
	}
	r.Header.Set("X-Explorer", "1")
	c := http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{}}
	got, err := c.Do(r)
	if err != nil {
		return false
	}
	defer got.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(got.Body, 100))
	return strings.Contains(string(b), "Brain app")
}

// suggestions lists the folders to offer on the first screen, if they exist.
func suggestions(own string, places Places) []Suggestion {
	out := []Suggestion{}
	seen := map[string]bool{}
	add := func(label, dir string) {
		if isFolder(dir) && !seen[whole(dir)] {
			seen[whole(dir)] = true
			out = append(out, Suggestion{label, dir})
		}
	}
	for _, v := range obsidianVaults() {
		add(filepath.Base(v), v)
	}
	add("Second Brain", filepath.Join(places.Documents, "Second Brain"))
	add("Second Brain", filepath.Join(places.Home, "OneDrive", "Documents", "Second Brain"))
	add("*sample", filepath.Join(own, "sample-notes"))
	return out
}
