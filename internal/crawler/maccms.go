package crawler

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"lumentv/internal/store"
)

type Episode struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type VideoItem struct {
	Key        string    `json:"key"`
	SourceID   string    `json:"source_id"`
	SourceName string    `json:"source_name"`
	VodID      string    `json:"vod_id"`
	Title      string    `json:"title"`
	Poster     string    `json:"poster"`
	Year       string    `json:"year"`
	Area       string    `json:"area"`
	TypeName   string    `json:"type_name"`
	Remarks    string    `json:"remarks"`
	Actor      string    `json:"actor"`
	Director   string    `json:"director"`
	Blurb      string    `json:"blurb"`
	Episodes   []Episode `json:"episodes,omitempty"`
}

type macCMSResp struct {
	Code int `json:"code"`
	List []struct {
		VodID       any    `json:"vod_id"`
		VodName     string `json:"vod_name"`
		VodPic      string `json:"vod_pic"`
		VodYear     string `json:"vod_year"`
		VodArea     string `json:"vod_area"`
		TypeName    string `json:"type_name"`
		VodRemarks  string `json:"vod_remarks"`
		VodActor    string `json:"vod_actor"`
		VodDirector string `json:"vod_director"`
		VodContent  string `json:"vod_content"`
		VodBlurb    string `json:"vod_blurb"`
		VodPlayFrom string `json:"vod_play_from"`
		VodPlayURL  string `json:"vod_play_url"`
	} `json:"list"`
}

var (
	htmlTagRe = regexp.MustCompile(`<[^>]*>`)
	httpCli   = &http.Client{
		Timeout: 8 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}
)

func cleanHTML(s string) string {
	s = htmlTagRe.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "&nbsp;", " ")
	return strings.TrimSpace(s)
}

func parseEpisodes(playFrom, playURL string) []Episode {
	if playURL == "" {
		return nil
	}
	groups := strings.Split(playURL, "$$$")
	froms := strings.Split(playFrom, "$$$")

	bestIdx := 0
	for i, f := range froms {
		lf := strings.ToLower(f)
		if strings.Contains(lf, "m3u8") {
			bestIdx = i
			break
		}
	}
	if bestIdx >= len(groups) {
		bestIdx = 0
	}

	raw := groups[bestIdx]
	parts := strings.Split(raw, "#")
	eps := make([]Episode, 0, len(parts))
	for idx, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		kv := strings.SplitN(p, "$", 2)
		if len(kv) == 2 {
			eps = append(eps, Episode{Name: strings.TrimSpace(kv[0]), URL: strings.TrimSpace(kv[1])})
		} else {
			eps = append(eps, Episode{Name: fmt.Sprintf("第%d集", idx+1), URL: kv[0]})
		}
	}
	return eps
}

func fetchMacCMS(ctx context.Context, src store.Source, params url.Values) ([]VideoItem, error) {
	base := strings.TrimSpace(src.API)
	if base == "" {
		return nil, fmt.Errorf("empty api")
	}
	u, err := url.Parse(base)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	for k, vals := range params {
		for _, v := range vals {
			q.Set(k, v)
		}
	}
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15")
	req.Header.Set("Accept", "application/json,text/plain,*/*")

	resp, err := httpCli.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}

	var parsed macCMSResp
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}

	out := make([]VideoItem, 0, len(parsed.List))
	for _, it := range parsed.List {
		vodID := fmt.Sprintf("%v", it.VodID)
		blurb := cleanHTML(it.VodContent)
		if blurb == "" {
			blurb = cleanHTML(it.VodBlurb)
		}
		out = append(out, VideoItem{
			Key:        src.ID + ":" + vodID,
			SourceID:   src.ID,
			SourceName: src.Name,
			VodID:      vodID,
			Title:      strings.TrimSpace(it.VodName),
			Poster:     strings.TrimSpace(it.VodPic),
			Year:       strings.TrimSpace(it.VodYear),
			Area:       strings.TrimSpace(it.VodArea),
			TypeName:   strings.TrimSpace(it.TypeName),
			Remarks:    strings.TrimSpace(it.VodRemarks),
			Actor:      strings.TrimSpace(it.VodActor),
			Director:   strings.TrimSpace(it.VodDirector),
			Blurb:      blurb,
			Episodes:   parseEpisodes(it.VodPlayFrom, it.VodPlayURL),
		})
	}
	return out, nil
}

func SearchAll(ctx context.Context, sources []store.Source, keyword string) []VideoItem {
	var (
		wg  sync.WaitGroup
		mu  sync.Mutex
		res []VideoItem
	)
	for _, s := range sources {
		if !s.Enabled {
			continue
		}
		wg.Add(1)
		go func(src store.Source) {
			defer wg.Done()
			cctx, cancel := context.WithTimeout(ctx, 7*time.Second)
			defer cancel()
			q := url.Values{}
			q.Set("ac", "detail")
			q.Set("wd", keyword)
			items, err := fetchMacCMS(cctx, src, q)
			if err != nil {
				return
			}
			mu.Lock()
			res = append(res, items...)
			mu.Unlock()
		}(s)
	}
	wg.Wait()
	return res
}

func FetchLatest(ctx context.Context, sources []store.Source) []VideoItem {
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		seen = map[string]bool{}
		res  []VideoItem
	)
	limitSources := 0
	for _, s := range sources {
		if !s.Enabled {
			continue
		}
		limitSources++
		if limitSources > 8 {
			break
		}
		wg.Add(1)
		go func(src store.Source) {
			defer wg.Done()
			for _, pg := range []string{"1", "2"} {
				cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
				q := url.Values{}
				q.Set("ac", "detail")
				q.Set("pg", pg)
				items, err := fetchMacCMS(cctx, src, q)
				cancel()
				if err != nil {
					break
				}
				mu.Lock()
				for _, it := range items {
					if it.Title == "" || strings.Contains(it.TypeName, "解说") || strings.Contains(it.Title, "解说") {
						continue
					}
					if seen[it.Title] {
						continue
					}
					seen[it.Title] = true
					res = append(res, it)
				}
				mu.Unlock()
			}
		}(s)
	}
	wg.Wait()
	return res
}

func FetchDetail(ctx context.Context, src store.Source, vodID string) (*VideoItem, error) {
	q := url.Values{}
	q.Set("ac", "detail")
	q.Set("ids", vodID)
	items, err := fetchMacCMS(ctx, src, q)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("not found")
	}
	return &items[0], nil
}
