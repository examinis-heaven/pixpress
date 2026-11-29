package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"compres-foto/internal/converter"
	"compres-foto/internal/updater"
)

const appVersion = "0.0.1"

//go:embed ui/index.html
var uiFS embed.FS

type storedFile struct {
	ID       string
	Filename string
	MIME     string
	Data     []byte
}

type fileStore struct {
	mu    sync.RWMutex
	files map[string]storedFile
}

func newFileStore() *fileStore {
	return &fileStore{files: make(map[string]storedFile)}
}

func (s *fileStore) Put(filename, mime string, data []byte) string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	id := hex.EncodeToString(b)

	s.mu.Lock()
	s.files[id] = storedFile{
		ID:       id,
		Filename: filename,
		MIME:     mime,
		Data:     data,
	}
	s.mu.Unlock()
	return id
}

func (s *fileStore) Get(id string) (storedFile, bool) {
	s.mu.RLock()
	f, ok := s.files[id]
	s.mu.RUnlock()
	return f, ok
}

func (s *fileStore) Clear() {
	s.mu.Lock()
	s.files = make(map[string]storedFile)
	s.mu.Unlock()
}

type convertResponse struct {
	ID           string           `json:"id"`
	Filename     string           `json:"filename"`
	DownloadURL  string           `json:"downloadUrl"`
	Result       converter.Result `json:"result"`
	DurationMs   int64            `json:"durationMs"`
	ErrorMessage string           `json:"error,omitempty"`
}

func main() {
	updater.CleanupOldBinary()

	var (
		port      int
		noBrowser bool
	)
	flag.IntVar(&port, "port", 0, "Port server lokal (0 = pilih otomatis)")
	flag.BoolVar(&noBrowser, "no-browser", false, "Jangan buka jendela aplikasi secara otomatis")
	flag.Parse()

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("Gagal membuka port lokal: %v", err)
	}

	url := fmt.Sprintf("http://%s", ln.Addr().String())
	store := newFileStore()

	mux := http.NewServeMux()
	var srv *http.Server

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		data, err := uiFS.ReadFile("ui/index.html")
		if err != nil {
			http.Error(w, "UI tidak ditemukan", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(data)
	})

	mux.HandleFunc("/api/formats", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"version": appVersion,
			"formats": converter.AllFormats,
		})
	})

	mux.HandleFunc("/api/convert", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "metode harus POST"})
			return
		}

		// Batas upload 128 MB per file
		if err := r.ParseMultipartForm(128 << 20); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "gagal membaca form upload: " + err.Error()})
			return
		}

		file, header, err := r.FormFile("file")
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "file gambar tidak ditemukan"})
			return
		}
		defer file.Close()

		rawInput, err := io.ReadAll(file)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal membaca isi file"})
			return
		}

		targetFmt, err := converter.ParseOutputFormat(r.FormValue("format"))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}

		opts := converter.Options{
			TargetFormat: targetFmt,
			Quality:      parseIntDefault(r.FormValue("quality"), 80),
			Effort:       parseIntDefault(r.FormValue("effort"), 6),
			Lossless:     r.FormValue("lossless") == "true" || r.FormValue("lossless") == "1",
			MaxWidth:     parseIntDefault(r.FormValue("width"), 0),
			MaxHeight:    parseIntDefault(r.FormValue("height"), 0),
			KeepSmaller:  r.FormValue("keepSmaller") == "true" || r.FormValue("keepSmaller") == "1",
		}

		start := time.Now()
		outBytes, res, err := converter.ProcessBytes(rawInput, header.Filename, opts)
		elapsed := time.Since(start)
		if err != nil {
			writeJSON(w, http.StatusUnprocessableEntity, convertResponse{
				ErrorMessage: err.Error(),
				DurationMs:   elapsed.Milliseconds(),
			})
			return
		}

		base := strings.TrimSuffix(filepath.Base(header.Filename), filepath.Ext(header.Filename))
		outName := base + res.OutputFormat.Extension()
		if res.InputFormat == res.OutputFormat {
			outName = base + "_compressed" + res.OutputFormat.Extension()
		}

		id := store.Put(outName, res.OutputFormat.MIME(), outBytes)
		writeJSON(w, http.StatusOK, convertResponse{
			ID:          id,
			Filename:    outName,
			DownloadURL: "/api/download/" + id,
			Result:      res,
			DurationMs:  elapsed.Milliseconds(),
		})
	})

	mux.HandleFunc("/api/download/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/api/download/")
		f, ok := store.Get(id)
		if !ok {
			http.Error(w, "File hasil tidak ditemukan atau sudah dibersihkan", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", f.MIME)
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", f.Filename))
		w.Header().Set("Content-Length", strconv.Itoa(len(f.Data)))
		_, _ = w.Write(f.Data)
	})

	mux.HandleFunc("/api/download-zip", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "metode harus POST", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			IDs []string `json:"ids"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.IDs) == 0 {
			http.Error(w, "daftar ID file kosong", http.StatusBadRequest)
			return
		}

		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		usedNames := make(map[string]int)

		for _, id := range req.IDs {
			f, ok := store.Get(id)
			if !ok {
				continue
			}
			name := f.Filename
			if count := usedNames[name]; count > 0 {
				ext := filepath.Ext(name)
				base := strings.TrimSuffix(name, ext)
				name = fmt.Sprintf("%s_%d%s", base, count+1, ext)
			}
			usedNames[f.Filename]++

			entry, err := zw.Create(name)
			if err != nil {
				continue
			}
			_, _ = entry.Write(f.Data)
		}
		_ = zw.Close()

		zipName := fmt.Sprintf("compres-foto_%s.zip", time.Now().Format("20060102_150405"))
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", zipName))
		w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))
		_, _ = w.Write(buf.Bytes())
	})

	mux.HandleFunc("/api/clear", func(w http.ResponseWriter, r *http.Request) {
		store.Clear()
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("/api/update/check", func(w http.ResponseWriter, r *http.Request) {
		info, err := updater.Check(appVersion, "compres-foto-gui")
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, info)
	})

	mux.HandleFunc("/api/update/apply", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "metode harus POST"})
			return
		}
		info, err := updater.Check(appVersion, "compres-foto-gui")
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		if !info.UpdateAvailable {
			writeJSON(w, http.StatusOK, map[string]any{
				"updated": false,
				"message": "Aplikasi sudah menggunakan versi terbaru (v" + info.CurrentVersion + ").",
				"info":    info,
			})
			return
		}
		if err := updater.Apply(info.DownloadURL); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"updated": true,
			"message": "Berhasil diperbarui ke v" + info.LatestVersion + "! Tutup dan buka ulang aplikasi untuk menjalankan versi terbaru.",
			"info":    info,
		})
	})

	mux.HandleFunc("/api/shutdown", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "shutting_down"})
		go func() {
			time.Sleep(150 * time.Millisecond)
			_ = srv.Shutdown(context.Background())
		}()
	})

	srv = &http.Server{Handler: mux}

	fmt.Printf("compres-foto-gui v%s berjalan di %s\n", appVersion, url)
	fmt.Println("Tekan Ctrl+C untuk menutup aplikasi.")

	if !noBrowser {
		go openAppWindow(url)
	}

	// Tangani Ctrl+C agar berhenti dengan rapi
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		_ = srv.Shutdown(context.Background())
	}()

	if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server GUI error: %v", err)
	}
}

// openAppWindow membuka antarmuka sebagai jendela desktop mandiri (Edge/Chrome App Mode)
// agar tampil seperti aplikasi desktop formal, atau fallback ke browser default.
func openAppWindow(url string) {
	time.Sleep(200 * time.Millisecond)
	if runtime.GOOS == "windows" {
		candidates := []string{
			filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(os.Getenv("ProgramFiles"), "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(os.Getenv("ProgramFiles(x86)"), "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(os.Getenv("LocalAppData"), "Google", "Chrome", "Application", "chrome.exe"),
		}
		for _, exe := range candidates {
			if exe != "" {
				if _, err := os.Stat(exe); err == nil {
					cmd := exec.Command(exe, "--app="+url, "--window-size=1200,800")
					if err := cmd.Start(); err == nil {
						return
					}
				}
			}
		}
		_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
		return
	}

	if runtime.GOOS == "darwin" {
		_ = exec.Command("open", url).Start()
		return
	}
	_ = exec.Command("xdg-open", url).Start()
}

func parseIntDefault(s string, def int) int {
	if s == "" {
		return def
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return v
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
