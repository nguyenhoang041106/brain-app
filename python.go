package main

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// asks prints the version, and whether windows can be made.
const asks = `import sys
try:
    import tkinter
    print("%d.%d yes" % sys.version_info[:2])
except Exception:
    print("%d.%d no" % sys.version_info[:2])`

// choosePython takes the first folder with a Python that is new enough for
// every tool, and returns its pythonw.exe, which opens no black window.
func choosePython(folders []string, ask func(python string) (string, error)) string {
	for _, f := range folders {
		p := filepath.Join(f, "pythonw.exe")
		if !isFile(p) {
			continue
		}
		said, err := ask(filepath.Join(f, "python.exe"))
		if err != nil {
			continue
		}
		var major, minor int
		var windows string
		if n, _ := fmt.Sscanf(strings.TrimSpace(said), "%d.%d %s", &major, &minor, &windows); n == 3 && major == 3 && minor >= 10 && windows == "yes" {
			return p
		}
	}
	return ""
}

// askPython starts a Python without a window.
func askPython(python string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, python, "-I", "-B", "-c", asks)
	hide(c)
	b, err := c.Output()
	return string(b), err
}
