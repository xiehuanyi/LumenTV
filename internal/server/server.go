package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"lumentv/internal/crawler"
	"lumentv/internal/store"
	"lumentv/web"
)

type Server struct {
	store *store.Store
	proxy *http.Client
}

func New(st *store.Store) *Server {
	return &Server{
		store: st,
		proxy: &http.Client{Timeout: 15 * time.Second},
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
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, u.String(), nil)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15")
	req.Header.Set("Referer", u.Scheme+"://"+u.Host+"/")

	resp, err := s.proxy.Do(req)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	if ct := resp.Header.Get("Content-Type"); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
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
