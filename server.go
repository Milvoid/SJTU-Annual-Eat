package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"SJTU-Annual-Eat/analysis"
	"SJTU-Annual-Eat/getdata"
)

// Each process holds one report. The unguessable path and same-origin check protect
// local data from unrelated websites; nothing is persisted unless downloaded.
type webSession struct {
	mu           sync.Mutex
	raw, report  []byte
	state        string
	busy         bool
	origin       string
	initialEmpty bool
	lastSeen     time.Time
	stop         chan struct{}
	stopOnce     sync.Once
}

func runWeb(args []string) error {
	fs := flag.NewFlagSet("SJTU-Annual-Eat", flag.ContinueOnError)
	input := fs.String("input", "", "启动时导入已有 JSON")
	noOpen := fs.Bool("no-open", false, "不自动打开浏览器")
	if err := fs.Parse(args); err != nil {
		return err
	}
	s := &webSession{lastSeen: time.Now(), stop: make(chan struct{})}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return errors.New("无法启动本地页面，请关闭程序后重试")
	}
	base := "http://" + listener.Addr().String()
	if *input != "" {
		raw, err := os.ReadFile(*input)
		if err != nil {
			return err
		}
		report, err := reportForSession(raw, 0, base, "")
		if errors.Is(err, analysis.ErrEmpty) {
			s.initialEmpty = true
		} else if err != nil {
			return err
		} else {
			s.raw, s.report = raw, report
		}
	}
	s.origin = base
	key := randomKey()
	prefix := "/" + key + "/"
	cookieName := "sjtu_" + fmt.Sprint(listener.Addr().(*net.TCPAddr).Port)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src data:; connect-src 'self'; frame-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		if r.Host != listener.Addr().String() {
			http.NotFound(w, r)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" && origin != base {
			http.Error(w, "请求来源不正确", http.StatusForbidden)
			return
		}
		returnToStart := r.URL.Path == "/" && r.Method == "GET" && r.Header.Get("Sec-Fetch-Mode") == "navigate"
		if site := r.Header.Get("Sec-Fetch-Site"); site == "cross-site" && !returnToStart {
			http.Error(w, "请从本地页面操作", http.StatusForbidden)
			return
		}
		if r.URL.Path == prefix && r.Method == "GET" {
			http.SetCookie(w, &http.Cookie{Name: cookieName, Value: key, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
			dest := "/"
			s.mu.Lock()
			ready := len(s.report) > 0
			s.mu.Unlock()
			if *input != "" && ready {
				dest = "/report"
			}
			http.Redirect(w, r, dest, http.StatusSeeOther)
			return
		}
		cookie, err := r.Cookie(cookieName)
		if err != nil || cookie.Value != key {
			http.NotFound(w, r)
			return
		}
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path != "" && path != "report" && path != "download" && path != "raw" && path != "status" && r.Method != "POST" {
			http.Error(w, "请从页面操作", http.StatusMethodNotAllowed)
			return
		}
		s.mu.Lock()
		s.lastSeen = time.Now()
		s.mu.Unlock()
		switch path {
		case "":
			if r.Method != "GET" {
				http.Error(w, "方法不支持", 405)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			s.mu.Lock()
			empty := s.initialEmpty
			s.initialEmpty = false
			s.mu.Unlock()
			now := time.Now().In(campusZone)
			pages.ExecuteTemplate(w, "start.html", map[string]any{"Copy": words["start"], "Title": word("start.title", "year", now.Year()), "Today": now.Format("2006-01-02"), "Begin": now.Format("2006") + "-01-01", "Empty": empty})
		case "heartbeat":
			w.WriteHeader(http.StatusNoContent)
		case "exit":
			s.stopOnce.Do(func() { close(s.stop) })
			w.WriteHeader(http.StatusNoContent)
		case "status":
			s.mu.Lock()
			ready := len(s.report) > 0
			s.mu.Unlock()
			writeJSON(w, map[string]any{"ready": ready, "today": time.Now().In(campusZone).Format("2006-01-02")})
		case "auth":
			s.mu.Lock()
			defer s.mu.Unlock()
			if s.busy {
				writeFailure(w, 409, "progress_build")
				return
			}
			state := randomKey()
			address, err := getdata.BuildAuthorizationURL(state)
			if err != nil {
				writeFailure(w, 400, "error_config")
				return
			}
			s.state = state
			writeJSON(w, map[string]string{"url": address})
		case "fetch", "import":
			s.generate(w, r, path)
		case "report", "download", "raw":
			s.mu.Lock()
			data := s.report
			if path == "raw" {
				data = s.raw
			}
			s.mu.Unlock()
			if len(data) == 0 {
				http.Error(w, "报告还没有准备好", 404)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			if path == "download" {
				w.Header().Set("Content-Disposition", `attachment; filename="SJTU-Annual-Report.html"`)
			}
			if path == "raw" {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Content-Disposition", `attachment; filename="eat-data.json"`)
			}
			w.Write(data)
		default:
			http.NotFound(w, r)
		}
	})
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	address := base + prefix
	fmt.Println("本地页面：", address)
	if !*noOpen {
		if err := openBrowser(address); err != nil {
			fmt.Println("浏览器未能自动打开，请复制上面的本地地址。")
		}
	}
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		server.Shutdown(ctx)
	}()
	for {
		select {
		case err := <-done:
			if errors.Is(err, http.ErrServerClosed) {
				return nil
			}
			return err
		case <-s.stop:
			return nil
		case <-ticker.C:
			s.mu.Lock()
			expired := !s.busy && time.Since(s.lastSeen) > 5*time.Minute
			s.mu.Unlock()
			if expired {
				return nil
			}
		}
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func (s *webSession) generate(w http.ResponseWriter, r *http.Request, kind string) {
	s.mu.Lock()
	if s.busy {
		s.mu.Unlock()
		writeFailure(w, 409, "progress_build")
		return
	}
	s.busy = true
	state := s.state
	s.mu.Unlock()
	defer func() { s.mu.Lock(); s.busy = false; s.lastSeen = time.Now(); s.mu.Unlock() }()
	r.Body = http.MaxBytesReader(w, r.Body, 32<<20)
	// Flush actual stage boundaries in request order. Fast local stages may finish in one frame.
	streamed := false
	send := func(kind, value string) {
		if !streamed {
			w.Header().Set("Content-Type", "application/x-ndjson")
			streamed = true
		}
		json.NewEncoder(w).Encode(map[string]string{kind: value})
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
	}
	fail := func(key string) {
		if streamed {
			send("error", key)
		} else {
			writeFailure(w, 400, key)
		}
	}
	var raw []byte
	var err error
	year := 0
	var dates string
	if kind == "import" {
		raw, err = io.ReadAll(r.Body)
		if err != nil {
			fail("error_import")
			return
		}
	} else {
		var in struct{ Address, Start, End string }
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			fail("paste_error")
			return
		}
		code, parseErr := getdata.ParseRedirect(in.Address, state)
		if parseErr != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(400)
			json.NewEncoder(w).Encode(map[string]string{"error": "paste_error", "detail": parseErr.Error()})
			return
		}
		begin, finish, y, rangeErr := dateRange(in.Start, in.End)
		if rangeErr != nil {
			fail("range_hint")
			return
		}
		year = y
		dates = reportDates(begin, finish)
		s.mu.Lock()
		s.state = ""
		s.mu.Unlock()
		send("progress", "progress_auth")
		raw, err = getdata.FetchWithProgress(r.Context(), code, begin.Unix(), finish.Unix(), func() { send("progress", "progress_fetch") })
		if err != nil {
			key := "error_network"
			if errors.Is(err, getdata.ErrExpired) {
				key = "error_expired"
			}
			var remote *getdata.RemoteError
			var code int
			if errors.As(err, &remote) {
				code = remote.Code
			}
			json.NewEncoder(w).Encode(map[string]any{"error": key, "code": code})
			return
		}
	}
	// Keep a normal HTTP failure for invalid imports before opening a progress stream.
	if kind == "fetch" {
		send("progress", "progress_build")
	}
	report, err := reportForSession(raw, year, s.origin, dates)
	if err != nil {
		if errors.Is(err, analysis.ErrEmpty) {
			fail("error_empty")
		} else {
			fail("error_import")
		}
		return
	}
	s.mu.Lock()
	s.raw, s.report = raw, report
	s.mu.Unlock()
	send("result", "ready")
}

func writeFailure(w http.ResponseWriter, status int, key string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": key})
}
