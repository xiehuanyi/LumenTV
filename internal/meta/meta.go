package meta

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type DiscoverItem struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Poster   string `json:"poster"`
	Backdrop string `json:"backdrop,omitempty"`
	Rating   string `json:"rating,omitempty"`
	Year     string `json:"year,omitempty"`
	Category string `json:"category,omitempty"`
	Overview string `json:"overview,omitempty"`
	Provider string `json:"provider"` // "tmdb" | "douban"
}

type Shelf struct {
	Title string         `json:"title"`
	Style string         `json:"style"` // "poster" | "wide" | "top10"
	Items []DiscoverItem `json:"items"`
}

type DiscoverResponse struct {
	Provider string         `json:"provider"`
	Hero     []DiscoverItem `json:"hero"`
	Top10    []DiscoverItem `json:"top10"`
	Shelves  []Shelf        `json:"shelves"`
}

type Service struct {
	cli      *http.Client
	mu       sync.Mutex
	cacheKey string
	cacheAt  time.Time
	cached   *DiscoverResponse
}

func New() *Service {
	return &Service{
		cli: &http.Client{
			Timeout: 8 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			},
		},
	}
}

func (s *Service) InvalidateCache() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cached = nil
}

func (s *Service) Discover(ctx context.Context, tmdbKey string) (*DiscoverResponse, error) {
	tmdbKey = strings.TrimSpace(tmdbKey)
	key := "douban"
	if tmdbKey != "" {
		key = "tmdb:" + tmdbKey
	}

	s.mu.Lock()
	if s.cached != nil && s.cacheKey == key && time.Since(s.cacheAt) < 10*time.Minute {
		res := s.cached
		s.mu.Unlock()
		return res, nil
	}
	s.mu.Unlock()

	var (
		res *DiscoverResponse
		err error
	)
	if tmdbKey != "" {
		res, err = s.fetchTMDB(ctx, tmdbKey)
	}
	if res == nil || len(res.Hero) == 0 {
		res, err = s.fetchDouban(ctx)
	}
	if err != nil || res == nil {
		return nil, err
	}

	s.mu.Lock()
	s.cacheKey = key
	s.cacheAt = time.Now()
	s.cached = res
	s.mu.Unlock()
	return res, nil
}

func (s *Service) getJSON(ctx context.Context, rawURL string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15")
	req.Header.Set("Accept", "application/json,text/plain,*/*")
	if strings.Contains(rawURL, "douban.com") {
		req.Header.Set("Referer", "https://movie.douban.com/")
	}
	resp, err := s.cli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("http %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	return json.Unmarshal(body, out)
}

func (s *Service) fetchTMDB(ctx context.Context, apiKey string) (*DiscoverResponse, error) {
	type tmdbItem struct {
		ID           int     `json:"id"`
		Title        string  `json:"title"`
		Name         string  `json:"name"`
		PosterPath   string  `json:"poster_path"`
		BackdropPath string  `json:"backdrop_path"`
		VoteAverage  float64 `json:"vote_average"`
		ReleaseDate  string  `json:"release_date"`
		FirstAirDate string  `json:"first_air_date"`
		Overview     string  `json:"overview"`
	}
	type tmdbResp struct {
		Results []tmdbItem `json:"results"`
	}

	fetch := func(path, cat string) []DiscoverItem {
		u := fmt.Sprintf("https://api.themoviedb.org/3/%s?api_key=%s&language=zh-CN&page=1", path, url.QueryEscape(apiKey))
		var r tmdbResp
		if err := s.getJSON(ctx, u, &r); err != nil {
			return nil
		}
		out := make([]DiscoverItem, 0, len(r.Results))
		for _, it := range r.Results {
			title := it.Title
			if title == "" {
				title = it.Name
			}
			if title == "" || it.PosterPath == "" {
				continue
			}
			date := it.ReleaseDate
			if date == "" {
				date = it.FirstAirDate
			}
			year := ""
			if len(date) >= 4 {
				year = date[:4]
			}
			backdrop := ""
			if it.BackdropPath != "" {
				backdrop = "https://image.tmdb.org/t/p/w1280" + it.BackdropPath
			}
			out = append(out, DiscoverItem{
				ID:       fmt.Sprintf("tmdb:%d", it.ID),
				Title:    title,
				Poster:   "https://image.tmdb.org/t/p/w500" + it.PosterPath,
				Backdrop: backdrop,
				Rating:   fmt.Sprintf("%.1f", it.VoteAverage),
				Year:     year,
				Category: cat,
				Overview: it.Overview,
				Provider: "tmdb",
			})
		}
		return out
	}

	var (
		wg       sync.WaitGroup
		trending []DiscoverItem
		movies   []DiscoverItem
		tvs      []DiscoverItem
		topRated []DiscoverItem
	)
	wg.Add(4)
	go func() { defer wg.Done(); trending = fetch("trending/all/week", "本周热播") }()
	go func() { defer wg.Done(); movies = fetch("movie/popular", "热门电影") }()
	go func() { defer wg.Done(); tvs = fetch("tv/popular", "精选剧集") }()
	go func() { defer wg.Done(); topRated = fetch("movie/top_rated", "高分佳作") }()
	wg.Wait()

	if len(trending) == 0 && len(movies) == 0 {
		return nil, fmt.Errorf("tmdb empty")
	}

	hero := make([]DiscoverItem, 0, 6)
	for _, it := range trending {
		if it.Backdrop != "" {
			hero = append(hero, it)
			if len(hero) == 6 {
				break
			}
		}
	}
	if len(hero) == 0 && len(movies) > 0 {
		hero = movies[:min(6, len(movies))]
	}

	top10 := trending
	if len(top10) > 10 {
		top10 = top10[:10]
	}

	shelves := []Shelf{}
	if len(tvs) > 0 {
		shelves = append(shelves, Shelf{Title: "精选剧集", Style: "wide", Items: tvs})
	}
	if len(movies) > 0 {
		shelves = append(shelves, Shelf{Title: "热门电影", Style: "poster", Items: movies})
	}
	if len(topRated) > 0 {
		shelves = append(shelves, Shelf{Title: "高分佳作", Style: "poster", Items: topRated})
	}

	return &DiscoverResponse{
		Provider: "tmdb",
		Hero:     hero,
		Top10:    top10,
		Shelves:  shelves,
	}, nil
}

func (s *Service) fetchDouban(ctx context.Context) (*DiscoverResponse, error) {
	type dbResp struct {
		Subjects []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
			Rate  string `json:"rate"`
			Cover string `json:"cover"`
		} `json:"subjects"`
	}

	fetch := func(mediaType, tag, cat string, limit int) []DiscoverItem {
		u := fmt.Sprintf("https://movie.douban.com/j/search_subjects?type=%s&tag=%s&sort=recommend&page_limit=%d&page_start=0",
			mediaType, url.QueryEscape(tag), limit)
		var r dbResp
		if err := s.getJSON(ctx, u, &r); err != nil {
			return nil
		}
		out := make([]DiscoverItem, 0, len(r.Subjects))
		for _, it := range r.Subjects {
			if it.Title == "" || it.Cover == "" {
				continue
			}
			// 升级为高清豆瓣大图
			poster := strings.ReplaceAll(it.Cover, "s_ratio_poster", "l")
			out = append(out, DiscoverItem{
				ID:       "douban:" + it.ID,
				Title:    it.Title,
				Poster:   poster,
				Rating:   it.Rate,
				Category: cat,
				Overview: fmt.Sprintf("豆瓣评分 %s · 点击「立即播放」自动聚合你的全部影视源并一键换源。", it.Rate),
				Provider: "douban",
			})
		}
		return out
	}

	var (
		wg     sync.WaitGroup
		movies []DiscoverItem
		tvs    []DiscoverItem
		anime  []DiscoverItem
		shows  []DiscoverItem
	)
	wg.Add(4)
	go func() { defer wg.Done(); movies = fetch("movie", "热门", "热门电影", 20) }()
	go func() { defer wg.Done(); tvs = fetch("tv", "热门", "精选剧集", 20) }()
	go func() { defer wg.Done(); anime = fetch("tv", "日本动画", "人气动漫", 18) }()
	go func() { defer wg.Done(); shows = fetch("tv", "综艺", "综艺娱乐", 16) }()
	wg.Wait()

	if len(movies) == 0 && len(tvs) == 0 {
		return nil, fmt.Errorf("douban empty")
	}

	hero := make([]DiscoverItem, 0, 6)
	for i := 0; i < 3 && i < len(movies); i++ {
		hero = append(hero, movies[i])
	}
	for i := 0; i < 3 && i < len(tvs); i++ {
		hero = append(hero, tvs[i])
	}

	top10 := make([]DiscoverItem, 0, 10)
	for i := 0; i < 5 && i < len(movies); i++ {
		top10 = append(top10, movies[i])
	}
	for i := 0; i < 5 && i < len(tvs); i++ {
		top10 = append(top10, tvs[i])
	}

	shelves := []Shelf{}
	if len(movies) > 0 {
		shelves = append(shelves, Shelf{Title: "热门电影", Style: "poster", Items: movies})
	}
	if len(tvs) > 0 {
		shelves = append(shelves, Shelf{Title: "精选剧集", Style: "poster", Items: tvs})
	}
	if len(anime) > 0 {
		shelves = append(shelves, Shelf{Title: "人气动漫", Style: "poster", Items: anime})
	}
	if len(shows) > 0 {
		shelves = append(shelves, Shelf{Title: "综艺娱乐", Style: "poster", Items: shows})
	}

	return &DiscoverResponse{
		Provider: "douban",
		Hero:     hero,
		Top10:    top10,
		Shelves:  shelves,
	}, nil
}
