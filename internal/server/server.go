package server

import (
	"crypto/tls"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"lumentv/internal/crawler"
	"lumentv/internal/meta"
	"lumentv/internal/store"
	"lumentv/web"
)

type Server struct {
	store *store.Store
	meta  *meta.Service
	proxy *http.Client
}

func New(st *store.Store) *Server {
	tr := &http.Transport{
		TLSClientConfig:     &tls.Config{InsecureSkipVerify: true},
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		IdleConnTimeout:     60 * time.Second,
	}
	return &Server{
		store: st,
		meta:  meta.New(),
		proxy: &http.Client{Timeout: 12 * time.Second, Transport: tr},
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/sources", s.handleSources)
	mux.HandleFunc("/api/settings", s.handleSettings)
	mux.HandleFunc("/api/discover", s.handleDiscover)
	mux.HandleFunc("/api/fetch-text", s.handleFetchText)
	mux.HandleFunc("/api/read-local", s.handleReadLocal)
	mux.HandleFunc("/api/search", s.handleSearch)
	mux.HandleFunc("/api/home", s.handleHome)
	mux.HandleFunc("/api/detail", s.handleDetail)
	mux.HandleFunc("/api/favorites", s.handleFavorites)
	mux.HandleFunc("/api/history", s.handleHistory)
	mux.HandleFunc("/api/proxy", s.handleProxy)

	mux.Handle("/", http.FileServer(http.FS(web.Assets)))
	return mux
}

func (s *Server) handleSources(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"sources": s.store.GetSources()})
	case http.MethodPost, http.MethodPut:
		var req struct {
			Sources []store.Source `json:"sources"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		if err := s.store.SaveSources(req.Sources); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "sources": req.Sources})
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	kw := strings.TrimSpace(r.URL.Query().Get("q"))
	if kw == "" {
		writeJSON(w, http.StatusOK, map[string]any{"items": []crawler.VideoItem{}})
		return
	}
	items := crawler.SearchAll(r.Context(), s.store.GetSources(), kw)
	if items == nil {
		items = []crawler.VideoItem{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.store.GetSettings())
	case http.MethodPost, http.MethodPut:
		var cfg store.Settings
		if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		if err := s.store.SaveSettings(cfg); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		s.meta.InvalidateCache()
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "settings": cfg})
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleDiscover(w http.ResponseWriter, r *http.Request) {
	cfg := s.store.GetSettings()
	res, err := s.meta.Discover(r.Context(), cfg.TMDBKey)
	if err != nil || res == nil {
		writeJSON(w, http.StatusOK, map[string]any{"provider": "none", "hero": []any{}, "top10": []any{}, "shelves": []any{}})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	sources := s.store.GetSources()
	items := crawler.FetchLatest(r.Context(), sources)
	if items == nil {
		items = []crawler.VideoItem{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items":        items,
		"source_count": len(sources),
	})
}

func (s *Server) handleDetail(w http.ResponseWriter, r *http.Request) {
	sourceID := r.URL.Query().Get("source_id")
	vodID := r.URL.Query().Get("vod_id")
	var target *store.Source
	for _, src := range s.store.GetSources() {
		if src.ID == sourceID {
			cp := src
			target = &cp
			break
		}
	}
	if target == nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "source not found"})
		return
	}
	item, err := crawler.FetchDetail(r.Context(), *target, vodID)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"item": item})
}

func (s *Server) handleFavorites(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"favorites": s.store.GetFavorites()})
	case http.MethodPost:
		var fav store.Favorite
		if err := json.NewDecoder(r.Body).Decode(&fav); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		added, err := s.store.ToggleFavorite(fav)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"added": added})
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"history": s.store.GetHistory()})
	case http.MethodPost:
		var item store.HistoryItem
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		if err := s.store.UpsertHistory(item); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	case http.MethodDelete:
		key := r.URL.Query().Get("key")
		if err := s.store.DeleteHistory(key); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleProxy(w http.ResponseWriter, r *http.Request) {
	rawURL := r.URL.Query().Get("url")
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	doReq := func(withReferer bool) (*http.Response, error) {
		req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, u.String(), nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15")
		req.Header.Set("Accept", "image/avif,image/webp,image/apng,image/*,*/*;q=0.8")
		if withReferer {
			if strings.Contains(u.Host, "doubanio.com") {
				req.Header.Set("Referer", "https://movie.douban.com/")
			} else {
				req.Header.Set("Referer", u.Scheme+"://"+u.Host+"/")
			}
		}
		return s.proxy.Do(req)
	}

	firstWithRef := strings.Contains(u.Host, "doubanio.com")
	resp, err := doReq(firstWithRef)
	if err == nil && (resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnauthorized) {
		resp.Body.Close()
		resp, err = doReq(!firstWithRef)
	}
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	if ct := resp.Header.Get("Content-Type"); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}

func (s *Server) handleFetchText(w http.ResponseWriter, r *http.Request) {
	rawURL := strings.TrimSpace(r.URL.Query().Get("url"))
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "无效的 HTTP/HTTPS 链接"})
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, u.String(), nil)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15")
	resp, err := s.proxy.Do(req)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"text": string(body)})
}

func (s *Server) handleReadLocal(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimSpace(r.URL.Query().Get("path"))
	p = strings.Trim(p, `"'`)
	if p == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "路径不能为空"})
		return
	}
	b, err := os.ReadFile(p)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"text": string(b)})
}
