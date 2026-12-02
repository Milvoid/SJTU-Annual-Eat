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
	mu          sync.Mutex
	raw, report []byte
	state       string
	busy        bool
	lastSeen    time.Time
	stop        chan struct{}
	stopOnce    sync.Once
}

func runWeb(args []string) error {
	fs := flag.NewFlagSet("SJTU-Annual-Eat", flag.ContinueOnError)
	input := fs.String("input", "", "启动时导入已有 JSON")
	noOpen := fs.Bool("no-open", false, "不自动打开浏览器")
	if err := fs.Parse(args); err != nil {
		return err
	}
	s := &webSession{lastSeen: time.Now(), stop: make(chan struct{})}
	if *input != "" {
		raw, err := os.ReadFile(*input)
		if err != nil {
			return err
		}
		report, err := analysis.Render(raw, reportTemplate, 0)
		if err != nil {
			return err
		}
		s.raw, s.report = raw, report
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return errors.New("无法启动本地页面，请关闭程序后重试")
	}
	base := "http://" + listener.Addr().String()
	prefix := "/" + randomKey() + "/"
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; frame-src 'self'; frame-ancestors 'self'; base-uri 'none'; form-action 'none'")
		if r.Host != listener.Addr().String() || !strings.HasPrefix(r.URL.Path, prefix) {
			http.NotFound(w, r)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" && origin != base {
			http.Error(w, "请求来源不正确", http.StatusForbidden)
			return
		}
		if site := r.Header.Get("Sec-Fetch-Site"); site == "cross-site" {
			http.Error(w, "请从本地页面操作", http.StatusForbidden)
			return
		}
		path := strings.TrimPrefix(r.URL.Path, prefix)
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
			io.WriteString(w, startTemplate)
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
				http.Error(w, "正在整理报告，请稍等", 409)
				return
			}
			state := randomKey()
			address, err := getdata.BuildAuthorizationURL(state)
			if err != nil {
				http.Error(w, err.Error(), 400)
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
		http.Error(w, "正在整理报告，请稍等", 409)
		return
	}
	s.busy = true
	state := s.state
	s.mu.Unlock()
	defer func() { s.mu.Lock(); s.busy = false; s.lastSeen = time.Now(); s.mu.Unlock() }()
	r.Body = http.MaxBytesReader(w, r.Body, 32<<20)
	var raw []byte
	var err error
	year := 0
	if kind == "import" {
		raw, err = io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "文件太大或未能读取，请选择小于 32 MB 的 JSON 文件", 400)
			return
		}
	} else {
		var in struct{ Address, Start, End string }
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			http.Error(w, "未能识别粘贴的内容，请重试", 400)
			return
		}
		code, parseErr := getdata.ParseRedirect(in.Address, state)
		if parseErr != nil {
			http.Error(w, parseErr.Error(), 400)
			return
		}
		begin, finish, y, rangeErr := dateRange(in.Start, in.End)
		if rangeErr != nil {
			http.Error(w, rangeErr.Error(), 400)
			return
		}
		year = y
		// Authorization codes are single-use, even if the remote request fails.
		s.mu.Lock()
		s.state = ""
		s.mu.Unlock()
		raw, err = getdata.Fetch(r.Context(), code, begin.Unix(), finish.Unix())
	}
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	report, err := analysis.Render(raw, reportTemplate, year)
	if err != nil {
		http.Error(w, "无法生成报告：请确认文件是思源码消费 JSON，且包含有效消费记录", 400)
		return
	}
	s.mu.Lock()
	s.raw, s.report = raw, report
	s.mu.Unlock()
	writeJSON(w, map[string]bool{"ok": true})
}
