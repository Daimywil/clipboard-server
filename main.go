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
// file clipboard handler
// -------------------------
func fileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		fd, err := getFileFromClipboard()
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("X-File-Extension", fd.Extension)
		w.WriteHeader(http.StatusOK)
		w.Write(fd.Data)
		return
	}

	if r.Method == http.MethodPost {
		ext := r.URL.Query().Get("ext")
		if ext == "" {
			http.Error(w, "missing ?ext= parameter", http.StatusBadRequest)
			return
		}
		if ext[0] != '.' {
			ext = "." + ext
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err := putFileOnClipboard(ext, body); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
		return
	}

	w.WriteHeader(http.StatusMethodNotAllowed)
}

// -------------------------
// main
// -------------------------
func main() {
	cleanupClipboardFiles()

	http.HandleFunc("/", handler)
	http.HandleFunc("/file", fileHandler)

	http.ListenAndServe("127.0.0.1:"+port, nil)
}