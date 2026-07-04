package main

import (
	"io"
	"net/http"

	"golang.design/x/clipboard"
)

const port = "35359"

// -------------------------
// init clipboard backend
// -------------------------
func init() {
	err := clipboard.Init()
	if err != nil {
		panic("failed to initialize clipboard")
	}
}

// -------------------------
// set clipboard (PURE GO)
// -------------------------
func setClipboard(text string) {
	clipboard.Write(clipboard.FmtText, []byte(text))
}

// -------------------------
// get clipboard (PURE GO)
// -------------------------
func getClipboard() string {
	data := clipboard.Read(clipboard.FmtText)
	return string(data)
}

// -------------------------
// HTTP handler
// -------------------------
func handler(w http.ResponseWriter, r *http.Request) {

	// GET = read clipboard
	if r.Method == http.MethodGet {

		text := getClipboard()

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(text))
		return
	}

	// POST = set clipboard (RAW TEXT ONLY)
	if r.Method == http.MethodPost {

		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		setClipboard(string(body))

		w.WriteHeader(http.StatusNoContent)
		return
	}

	// anything else
	w.WriteHeader(http.StatusMethodNotAllowed)
}

// -------------------------
// main
// -------------------------
func main() {
	http.HandleFunc("/", handler)

	// no console interaction needed
	http.ListenAndServe("127.0.0.1:"+port, nil)
}