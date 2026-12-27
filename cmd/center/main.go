package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"time"
)

//go:embed meter.js
var js []byte

//go:embed wifi.html
var wireless []byte
var auth = &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func allowed(r *http.Request) bool {
	c, e := r.Cookie("simadmin_session")
	if e != nil {
		return false
	}
	req, _ := http.NewRequest("GET", "http://127.0.0.1:3000/api/auth/status", nil)
	req.AddCookie(c)
	res, e := auth.Do(req)
	if e != nil {
		return false
	}
	defer res.Body.Close()
	var s struct {
		Data struct {
			Configured, Authenticated bool
			Settings                  struct {
				Enabled bool `json:"password_protection_enabled"`
			}
		}
	}
	return res.StatusCode == 200 && json.NewDecoder(res.Body).Decode(&s) == nil && s.Data.Configured && s.Data.Authenticated && s.Data.Settings.Enabled
}
func main() {
	target, _ := url.Parse("http://127.0.0.1:3000")
	p := httputil.NewSingleHostReverseProxy(target)
	p.ModifyResponse = func(r *http.Response) error {
		if r.StatusCode != 200 || !strings.HasPrefix(r.Header.Get("Content-Type"), "text/html") || r.Request.Method != "GET" {
			return nil
		}
		b, e := io.ReadAll(r.Body)
		r.Body.Close()
		if e != nil {
			return e
		}
		b = bytes.Replace(b, []byte("</body>"), []byte(`<script defer src="/_410/meter.js"></script></body>`), 1)
		r.Body = io.NopCloser(bytes.NewReader(b))
		r.ContentLength = int64(len(b))
		r.Header.Set("Content-Length", strconv.Itoa(len(b)))
		r.Header.Set("Cache-Control", "no-store")
		r.Header.Del("ETag")
		return nil
	}
	m := httputil.NewSingleHostReverseProxy(target)
	m.Transport = &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", "/run/flow410/api.sock")
	}}
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" && r.Method != "HEAD" && r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+r.Host {
			http.Error(w, "Origin", 403)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/_410/") {
			w.Header().Set("Cache-Control", "no-store")
			switch r.URL.Path {
			case "/_410/meter.js":
				w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
				w.Write(js)
			case "/_410/wifi":
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Header().Set("X-Frame-Options", "DENY")
				w.Write(wireless)
			case "/_410/usage", "/_410/radio":
				if r.Method != "GET" && (r.Method != "POST" || r.Header.Get("X-Flow") != "1" || r.Header.Get("Origin") != "http://"+r.Host) {
					http.Error(w, "Invalid request", 403)
					return
				}
				if !allowed(r) {
					http.Error(w, "Login required", 401)
					return
				}
				r.Header.Del("Cookie")
				m.ServeHTTP(w, r)
			default:
				http.NotFound(w, r)
			}
			return
		}
		if strings.Contains(r.Header.Get("Accept"), "text/html") || r.URL.Path == "/" {
			r.Header.Set("Accept-Encoding", "identity")
			r.Header.Del("If-Modified-Since")
			r.Header.Del("If-None-Match")
		}
		p.ServeHTTP(w, r)
	})
	s := http.Server{Addr: "127.0.0.1:13080", ReadHeaderTimeout: 8 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(s.ListenAndServe())
}
