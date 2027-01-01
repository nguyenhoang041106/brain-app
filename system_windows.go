package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	shell = syscall.NewLazyDLL("shell32.dll")
	ole   = syscall.NewLazyDLL("ole32.dll")
	user  = syscall.NewLazyDLL("user32.dll")

	shGetKnownFolderPath     = shell.NewProc("SHGetKnownFolderPath")
	shellExecute             = shell.NewProc("ShellExecuteW")
	coTaskMemFree            = ole.NewProc("CoTaskMemFree")
	messageBox               = user.NewProc("MessageBoxW")
	enumWindows              = user.NewProc("EnumWindows")
	getWindowThreadProcessId = user.NewProc("GetWindowThreadProcessId")
	isWindowVisible          = user.NewProc("IsWindowVisible")
	setWindowPos             = user.NewProc("SetWindowPos")
	setForegroundWindow      = user.NewProc("SetForegroundWindow")
)

// findPlaces asks Windows, because these folders can be moved, for example into OneDrive.
func findPlaces() Places {
	home, _ := os.UserHomeDir()
	p := Places{home, filepath.Join(home, "Documents"), filepath.Join(home, "Downloads")}
	if d := knownFolder(syscall.GUID{Data1: 0xFDD39AD0, Data2: 0x238F, Data3: 0x46AF, Data4: [8]byte{0xAD, 0xB4, 0x6C, 0x85, 0x48, 0x03, 0x69, 0xC7}}); d != "" {
		p.Documents = d
	}
	if d := knownFolder(syscall.GUID{Data1: 0x374DE290, Data2: 0x123F, Data3: 0x4565, Data4: [8]byte{0x91, 0x64, 0x39, 0xC4, 0x92, 0x5E, 0x46, 0x7B}}); d != "" {
		p.Downloads = d
	}
	return p
}

func knownFolder(id syscall.GUID) string {
	var p *uint16
	r, _, _ := shGetKnownFolderPath.Call(uintptr(unsafe.Pointer(&id)), 0, 0, uintptr(unsafe.Pointer(&p)))
	defer coTaskMemFree.Call(uintptr(unsafe.Pointer(p)))
	if r != 0 || p == nil {
		return ""
	}
	n := 0
	for *(*uint16)(unsafe.Add(unsafe.Pointer(p), 2*n)) != 0 {
		n++
	}
	return syscall.UTF16ToString(unsafe.Slice(p, n))
}

func message(text string) {
	t, _ := syscall.UTF16PtrFromString(text)
	c, _ := syscall.UTF16PtrFromString("Brain app")
	messageBox.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x40|0x10000)
}

// openFile opens a file, a folder or an address with the program that Windows has for it.
func openFile(p string) error {
	verb, _ := syscall.UTF16PtrFromString("open")
	name, err := syscall.UTF16PtrFromString(p)
	if err != nil {
		return err
	}
	if r, _, err := shellExecute.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(name)), 0, 0, 1); r <= 32 {
		return err
	}
	return nil
}

// showWindow opens the page. Edge can show it without an address bar.
func showWindow(address string) error {
	for _, dir := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		edge := filepath.Join(os.Getenv(dir), "Microsoft", "Edge", "Application", "msedge.exe")
		if os.Getenv(dir) != "" && isFile(edge) && exec.Command(edge, "--app="+address).Start() == nil {
			return nil
		}
	}
	return openFile(address)
}

func hide(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}

// launch starts a program and brings its first window to the front. Without
// this the window can open behind the app.
func launch(program string, args []string, folder string) error {
	c, err := startProgram(program, args, folder)
	if err != nil {
		return err
	}
	go func() {
		for range 60 {
			time.Sleep(250 * time.Millisecond)
			if w := windowOf(uint32(c.Process.Pid)); w != 0 {
				const same = 1 | 2 | 0x40 // size and place stay, and it is shown
				setWindowPos.Call(w, ^uintptr(0), 0, 0, 0, 0, same)
				setWindowPos.Call(w, ^uintptr(1), 0, 0, 0, 0, same)
				setForegroundWindow.Call(w)
				return
			}
		}
	}()
	return nil
}

var (
	lookFor  uint32
	sawFor   uintptr
	eachOnce = make(chan bool, 1)
	each     = syscall.NewCallback(func(w, _ uintptr) uintptr {
		var pid uint32
		getWindowThreadProcessId.Call(w, uintptr(unsafe.Pointer(&pid)))
		if pid == lookFor {
			if seen, _, _ := isWindowVisible.Call(w); seen != 0 {
				sawFor = w
				return 0
			}
		}
		return 1
	})
)

func windowOf(pid uint32) uintptr {
	eachOnce <- true
	defer func() { <-eachOnce }()
	lookFor, sawFor = pid, 0
	enumWindows.Call(each, 0)
	return sawFor
}

// findPython looks for Thonny first, which brings its own Python, and then for others.
func findPython() string {
	var folders []string
	add := func(p string) {
		if p = strings.Trim(p, `" `); p != "" && !slices.Contains(folders, p) && !strings.Contains(p, `\WindowsApps`) {
			folders = append(folders, p)
		}
	}
	for _, root := range []syscall.Handle{syscall.HKEY_CURRENT_USER, syscall.HKEY_LOCAL_MACHINE} {
		if p := value(root, `Software\Microsoft\Windows\CurrentVersion\App Paths\thonny.exe`); p != "" {
			add(filepath.Dir(strings.Trim(p, `"`)))
		}
	}
	for _, p := range [][2]string{{"LOCALAPPDATA", `Programs\Thonny`}, {"ProgramFiles", "Thonny"}, {"ProgramFiles(x86)", "Thonny"}} {
		if d := os.Getenv(p[0]); d != "" {
			add(filepath.Join(d, p[1]))
		}
	}
	for _, root := range []syscall.Handle{syscall.HKEY_CURRENT_USER, syscall.HKEY_LOCAL_MACHINE} {
		list := keys(root, `Software\Python\PythonCore`)
		slices.Sort(list)
		slices.Reverse(list)
		for _, v := range list {
			add(strings.TrimRight(value(root, `Software\Python\PythonCore\`+v+`\InstallPath`), `\`))
		}
	}
	return choosePython(folders, askPython)
}

// value reads the main value of a key in the registry.
func value(root syscall.Handle, path string) string {
	p, _ := syscall.UTF16PtrFromString(path)
	var k syscall.Handle
	if syscall.RegOpenKeyEx(root, p, 0, syscall.KEY_READ, &k) != nil {
		return ""
	}
	defer syscall.RegCloseKey(k)
	buf := make([]uint16, 2048)
	size, kind := uint32(len(buf)*2-2), uint32(0)
	if syscall.RegQueryValueEx(k, nil, nil, &kind, (*byte)(unsafe.Pointer(&buf[0])), &size) != nil || kind != syscall.REG_SZ && kind != syscall.REG_EXPAND_SZ {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func keys(root syscall.Handle, path string) (out []string) {
	p, _ := syscall.UTF16PtrFromString(path)
	var k syscall.Handle
	if syscall.RegOpenKeyEx(root, p, 0, syscall.KEY_READ, &k) != nil {
		return nil
	}
	defer syscall.RegCloseKey(k)
	for i := uint32(0); ; i++ {
		buf := make([]uint16, 256)
		n := uint32(len(buf))
		if syscall.RegEnumKeyEx(k, i, &buf[0], &n, nil, nil, nil, nil) != nil {
			return out
		}
		out = append(out, syscall.UTF16ToString(buf))
	}
}
