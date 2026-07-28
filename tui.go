package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

type coord struct {
	X, Y int16
}

type smallRect struct {
	Left, Top, Right, Bottom int16
}

type consoleScreenBufferInfo struct {
	Size              coord
	CursorPosition    coord
	Attributes        uint16
	Window            smallRect
	MaximumWindowSize coord
}

var (
	modKernel32                = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleMode         = modKernel32.NewProc("GetConsoleMode")
	procSetConsoleMode         = modKernel32.NewProc("SetConsoleMode")
	procGetConsoleScreenBuf    = modKernel32.NewProc("GetConsoleScreenBufferInfo")
	origInMode                 uint32
	origOutMode                uint32
	rawModeEnabled             bool
)

func enableRawMode() error {
	if rawModeEnabled {
		return nil
	}
	if runtime.GOOS == "windows" {
		hIn, _ := syscall.GetStdHandle(syscall.STD_INPUT_HANDLE)
		ret, _, _ := procGetConsoleMode.Call(uintptr(hIn), uintptr(unsafe.Pointer(&origInMode)))
		if ret == 0 {
			return fmt.Errorf("not a terminal")
		}
		newIn := origInMode & ^uint32(0x0002|0x0004|0x0001)
		newIn |= 0x0200
		procSetConsoleMode.Call(uintptr(hIn), uintptr(newIn))

		hOut, _ := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE)
		ret, _, _ = procGetConsoleMode.Call(uintptr(hOut), uintptr(unsafe.Pointer(&origOutMode)))
		if ret != 0 {
			procSetConsoleMode.Call(uintptr(hOut), uintptr(origOutMode|0x0004))
		}
	} else {
		if err := exec.Command("stty", "-F", "/dev/tty", "cbreak", "-echo").Run(); err != nil {
			return fmt.Errorf("not a terminal")
		}
	}
	rawModeEnabled = true
	return nil
}

func disableRawMode() {
	if !rawModeEnabled {
		return
	}
	if runtime.GOOS == "windows" {
		if origInMode != 0 {
			hIn, _ := syscall.GetStdHandle(syscall.STD_INPUT_HANDLE)
			procSetConsoleMode.Call(uintptr(hIn), uintptr(origInMode))
		}
		if origOutMode != 0 {
			hOut, _ := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE)
			procSetConsoleMode.Call(uintptr(hOut), uintptr(origOutMode))
		}
	} else {
		exec.Command("stty", "-F", "/dev/tty", "sane").Run()
	}
	rawModeEnabled = false
}

func getTermSize() (int, int) {
	if runtime.GOOS == "windows" {
		h, _ := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE)
		var info consoleScreenBufferInfo
		ret, _, _ := procGetConsoleScreenBuf.Call(uintptr(h), uintptr(unsafe.Pointer(&info)))
		if ret != 0 {
			w := int(info.Window.Right - info.Window.Left + 1)
			h := int(info.Window.Bottom - info.Window.Top + 1)
			if w > 0 && h > 0 {
				return w, h
			}
		}
	} else {
		cmd := exec.Command("stty", "size")
		cmd.Stdin = os.Stdin
		out, err := cmd.Output()
		if err == nil {
			var h, w int
			if _, e := fmt.Sscanf(string(out), "%d %d", &h, &w); e == nil && w > 0 && h > 0 {
				return w, h
			}
		}
	}
	return 80, 24
}

func readKey() string {
	buf := make([]byte, 3)
	n, err := os.Stdin.Read(buf)
	if err != nil || n == 0 {
		return ""
	}
	if n == 3 && buf[0] == 0x1b && buf[1] == '[' {
		switch buf[2] {
		case 'A':
			return "up"
		case 'B':
			return "down"
		case 'C':
			return "right"
		case 'D':
			return "left"
		case 'H':
			return "home"
		case 'F':
			return "end"
		}
	}
	if n >= 1 && buf[0] == 0x1b {
		return "esc"
	}
	switch buf[0] {
	case 0x0d, 0x0a:
		return "enter"
	case 'q', 'Q':
		return "q"
	}
	return string(buf[:1])
}

func hideCursor() { fmt.Print("\033[?25l") }
func showCursor() { fmt.Print("\033[?25h") }
func clearScreen() { fmt.Print("\033[2J\033[H") }

func moveTo(row, col int) {
	fmt.Fprintf(os.Stdout, "\033[%d;%dH", row+1, col+1)
}

func clearLine() { fmt.Print("\033[K") }

func runTUI(platforms []platformItem) error {
	if err := enableRawMode(); err != nil {
		return err
	}
	defer disableRawMode()
	defer showCursor()

	hideCursor()
	defer showCursor()

	n := len(platforms)
	if n == 0 {
		return nil
	}

	sel := 0
	clearScreen()

	for {
		termW, termH := getTermSize()
		if termW < 20 {
			termW = 20
		}
		if termH < 5 {
			termH = 5
		}

		numCols := termW/2 - 2
		if numCols < 15 {
			numCols = termW - 4
		}
		previewCol := numCols + 3
		previewW := termW - previewCol - 2
		hasPreview := previewW >= 20

		listLines := termH - 3
		if listLines > n {
			listLines = n
		}
		start := sel - listLines/2
		if start < 0 {
			start = 0
		}
		if start+listLines > n {
			start = n - listLines
		}
		if start < 0 {
			start = 0
		}

		moveTo(0, 0)
		fmt.Print("\033[1mPlatforms:\033[0m")
		if hasPreview {
			moveTo(0, previewCol)
			fmt.Print("\033[1mPreview\033[0m")
		}

		var previewData string
		if hasPreview {
			d, _ := json.MarshalIndent(platforms[sel].data, "", "  ")
			previewData = string(d)
		}

		for i := 0; i < listLines; i++ {
			idx := start + i
			moveTo(1+i, 0)
			label := platforms[idx].label
			if len(label) > numCols {
				label = label[:numCols]
			}
			if idx == sel {
				fmt.Printf("\033[7m > %-*s\033[K\033[0m", numCols, label)
			} else {
				fmt.Printf("   %-*s\033[K", numCols, label)
			}
			if hasPreview && idx == sel {
				selRow := 1 + i
				maxPL := termH - 2 - selRow
				if maxPL < 0 {
					maxPL = 0
				}
				previewLines := strings.Split(previewData, "\n")
				for pi, pl := range previewLines {
					if pi >= maxPL {
						break
					}
					moveTo(selRow+pi, previewCol)
					line := pl
					if len(line) > previewW {
						line = line[:previewW]
					}
					fmt.Print("\033[36m" + line + "\033[K\033[0m")
				}
			}
		}

		for i := listLines; i < termH-2; i++ {
			moveTo(1+i, 0)
			clearLine()
		}
		for i := 0; i < termH-2; i++ {
			if hasPreview {
				moveTo(1+i, previewCol-1)
				fmt.Print("\033[37m\u2502\033[0m")
			}
		}

		moveTo(termH-2, 0)
		sep := strings.Repeat("\u2500", termW)
		fmt.Print("\033[K" + sep)
		moveTo(termH-1, 0)
		fmt.Print("\033[K\u2191\u2193 navigate  Enter select  q quit\033[0m")

		moveTo(1, 0)

		key := readKey()
		switch key {
		case "up":
			if sel > 0 {
				sel--
			}
		case "down":
			if sel < n-1 {
				sel++
			}
		case "enter":
			moveTo(termH-1, 0)
			clearLine()
			clearScreen()
			d, _ := json.MarshalIndent(platforms[sel].data, "", "  ")
			fmt.Print("\033[1m--- Selected Platform ---\033[0m\n")
			fmt.Print("\033[36m" + string(d) + "\033[0m\n")
			return nil
		case "esc", "q":
			clearScreen()
			return nil
		}
	}
}
