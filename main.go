package main

import (
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
)

const port = "35359"

// ---- clipboard helpers ----
func setClipboard(text string) error {
	switch runtime.GOOS {
	case "windows":
		cmd := exec.Command("cmd", "/c", "clip")
		cmd.Stdin = strings.NewReader(text)
		return cmd.Run()

	case "darwin":
		cmd := exec.Command("pbcopy")
		cmd.Stdin = strings.NewReader(text)
		return cmd.Run()

	default:
		// linux fallback
		cmd := exec.Command("sh", "-c", "xclip -selection clipboard")
		cmd.Stdin = strings.NewReader(text)
		return cmd.Run()
	}
}

func getClipboard() string {
	switch runtime.GOOS {
	case "windows":
		// PowerShell is simplest cross-win way
		out, _ := exec.Command("powershell", "-command", "Get-Clipboard").Output()
		return string(out)

	case "darwin":
		out, _ := exec.Command("pbpaste").Output()
		return string(out)

	default:
		out, _ := exec.Command("sh", "-c", "xclip -o -selection clipboard").Output()
		return string(out)
	}
}

func handler(w http.ResponseWriter, r *http.Request) {

	// -------------------------
	// GET = read clipboard
	// -------------------------
	if r.Method == http.MethodGet {

		text := getClipboard()

		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(text))
		return
	}

	// -------------------------
	// POST = set clipboard (RAW TEXT ONLY)
	// -------------------------
	if r.Method == http.MethodPost {

		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		text := string(body)

		_ = setClipboard(text)

		w.WriteHeader(http.StatusNoContent)
		return
	}

	// -------------------------
	// Anything else
	// -------------------------
	w.WriteHeader(http.StatusMethodNotAllowed)
}

func main() {
	http.HandleFunc("/", handler)

	fmt.Println("Clipboard server running on http://127.0.0.1:" + port)
	http.ListenAndServe("127.0.0.1:"+port, nil)
}