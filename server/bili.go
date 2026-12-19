package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sync"
	"time"
)

const (
	biliUA        = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0 Safari/537.36"
	biliReferer   = "https://www.bilibili.com/"
	biliStreamTTL = 15 * time.Minute
	biliAPIBase   = "https://api.bilibili.com"
)

var bvidPattern = regexp.MustCompile(`^BV[0-9A-Za-z]{10}$`)

type biliStream struct {
	urls   []string
	expire time.Time
}

// BiliService 负责把哔哩哔哩公开视频解析为 mp4 流地址并代理给本站播放器。
type BiliService struct {
	client *http.Client

	mu    sync.Mutex
	cache map[string]*biliStream

	cidMu sync.Mutex
	cids  map[string]int64

	coverMu sync.Mutex
	covers  map[string]string
}

func newBiliService() *BiliService {
	return &BiliService{
		client: &http.Client{Timeout: 25 * time.Second},
		cache:  map[string]*biliStream{},
		cids:   map[string]int64{},
		covers: map[string]string{},
	}
}

// SetCoverURL 注入封面原图地址，封面经本站代理后输出，规避 B 站图片防盗链。
func (b *BiliService) SetCoverURL(bvid, pic string) {
	if bvid == "" || pic == "" {
		return
	}
	b.coverMu.Lock()
	b.covers[bvid] = pic
	b.coverMu.Unlock()
}

// ServeCover 代理哔哩哔哩视频封面图。
func (b *BiliService) ServeCover(w http.ResponseWriter, r *http.Request, bvid string) error {
	b.coverMu.Lock()
	pic := b.covers[bvid]
	b.coverMu.Unlock()
	if pic == "" {
		return errors.New("cover not found")
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, pic, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", biliUA)
	req.Header.Set("Referer", biliReferer)
	resp, err := b.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("cover upstream status %d", resp.StatusCode)
	}
	ct := resp.Header.Get("Content-Type")
	if ct == "" {
		ct = "image/jpeg"
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, resp.Body)
	return nil
}

// SetKnownCID 注入内容数据里预先解析好的 cid，避免播放时再查一次 view 接口。
func (b *BiliService) SetKnownCID(bvid string, cid int64) {
	if bvid == "" || cid <= 0 {
		return
	}
	b.cidMu.Lock()
	b.cids[bvid] = cid
	b.cidMu.Unlock()
}

func (b *BiliService) getJSON(ctx context.Context, endpoint string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", biliUA)
	req.Header.Set("Referer", biliReferer)
	req.Header.Set("Origin", "https://www.bilibili.com")
	resp, err := b.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bilibili api status %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(out)
}

// BiliInfo 是一个 B 站视频的基本信息（后台绑定视频时用 view 接口解析）。
type BiliInfo struct {
	BVID     string `json:"bvid"`
	Title    string `json:"title"`
	Author   string `json:"author"`
	Duration int    `json:"duration"`
	Pic      string `json:"pic"`
	CID      int64  `json:"cid"`
	URL      string `json:"url"`
}

// Resolve 解析 BV 号对应的视频标题 / UP 主 / 时长 / 封面 / cid，供后台绑定视频时校验与预览。
func (b *BiliService) Resolve(ctx context.Context, bvid string) (*BiliInfo, error) {
	if !bvidPattern.MatchString(bvid) {
		return nil, errors.New("无效的 BV 号")
	}
	var view struct {
		Code int `json:"code"`
		Data struct {
			BVID     string `json:"bvid"`
			Title    string `json:"title"`
			Pic      string `json:"pic"`
			Duration int    `json:"duration"`
			CID      int64  `json:"cid"`
			Owner    struct {
				Name string `json:"name"`
			} `json:"owner"`
		} `json:"data"`
	}
	endpoint := fmt.Sprintf("%s/x/web-interface/view?bvid=%s", biliAPIBase, url.QueryEscape(bvid))
	if err := b.getJSON(ctx, endpoint, &view); err != nil {
		return nil, err
	}
	if view.Code != 0 {
		return nil, fmt.Errorf("bilibili view code %d", view.Code)
	}
	info := &BiliInfo{
		BVID: view.Data.BVID, Title: view.Data.Title, Author: view.Data.Owner.Name,
		Duration: view.Data.Duration, Pic: view.Data.Pic, CID: view.Data.CID,
		URL: "https://www.bilibili.com/video/" + bvid,
	}
	if info.BVID == "" {
		info.BVID = bvid
	}
	b.SetKnownCID(info.BVID, info.CID)
	b.SetCoverURL(info.BVID, info.Pic)
	return info, nil
}

func (b *BiliService) cidFor(ctx context.Context, bvid string) (int64, error) {
	b.cidMu.Lock()
	cid := b.cids[bvid]
	b.cidMu.Unlock()
	if cid > 0 {
		return cid, nil
	}
	var view struct {
		Code int `json:"code"`
		Data struct {
			CID   int64 `json:"cid"`
			Pages []struct {
				CID int64 `json:"cid"`
			} `json:"pages"`
		} `json:"data"`
	}
	endpoint := fmt.Sprintf("%s/x/web-interface/view?bvid=%s", biliAPIBase, url.QueryEscape(bvid))
	if err := b.getJSON(ctx, endpoint, &view); err != nil {
		return 0, err
	}
	if view.Code != 0 {
		return 0, fmt.Errorf("bilibili view code %d", view.Code)
	}
	cid = view.Data.CID
	if cid == 0 && len(view.Data.Pages) > 0 {
		cid = view.Data.Pages[0].CID
	}
	if cid == 0 {
		return 0, errors.New("bilibili cid not found")
	}
	b.cidMu.Lock()
	b.cids[bvid] = cid
	b.cidMu.Unlock()
	return cid, nil
}

func (b *BiliService) streamURLs(ctx context.Context, bvid string) ([]string, error) {
	b.mu.Lock()
	if st, ok := b.cache[bvid]; ok && time.Now().Before(st.expire) && len(st.urls) > 0 {
		urls := append([]string{}, st.urls...)
		b.mu.Unlock()
		return urls, nil
	}
	b.mu.Unlock()

	cid, err := b.cidFor(ctx, bvid)
	if err != nil {
		return nil, err
	}
	var play struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Durl []struct {
				URL       string   `json:"url"`
				BackupURL []string `json:"backup_url"`
			} `json:"durl"`
		} `json:"data"`
	}
	endpoint := fmt.Sprintf("%s/x/player/playurl?bvid=%s&cid=%d&qn=32&fnval=0&platform=html5&high_quality=1&otype=json",
		biliAPIBase, url.QueryEscape(bvid), cid)
	if err := b.getJSON(ctx, endpoint, &play); err != nil {
		return nil, err
	}
	if play.Code != 0 || len(play.Data.Durl) == 0 || play.Data.Durl[0].URL == "" {
		return nil, fmt.Errorf("bilibili playurl code %d: %s", play.Code, play.Message)
	}
	urls := []string{}
	for _, d := range play.Data.Durl {
		if d.URL != "" {
			urls = append(urls, d.URL)
		}
		urls = append(urls, d.BackupURL...)
	}
	b.mu.Lock()
	b.cache[bvid] = &biliStream{urls: urls, expire: time.Now().Add(biliStreamTTL)}
	b.mu.Unlock()
	return urls, nil
}

// Serve 代理哔哩哔哩视频流：透传 Range 请求以支持播放器拖动进度，失败时返回错误。
func (b *BiliService) Serve(w http.ResponseWriter, r *http.Request, bvid string) error {
	urls, err := b.streamURLs(r.Context(), bvid)
	if err != nil {
		return err
	}
	var lastErr error
	rangeHeader := r.Header.Get("Range")
	for _, u := range urls {
		req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, u, nil)
		if err != nil {
			lastErr = err
			continue
		}
		req.Header.Set("User-Agent", biliUA)
		req.Header.Set("Referer", biliReferer)
		req.Header.Set("Origin", "https://www.bilibili.com")
		if rangeHeader != "" {
			req.Header.Set("Range", rangeHeader)
		}
		resp, err := b.client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
			resp.Body.Close()
			lastErr = fmt.Errorf("upstream status %d", resp.StatusCode)
			continue
		}
		h := w.Header()
		ct := resp.Header.Get("Content-Type")
		if ct == "" {
			ct = "video/mp4"
		}
		h.Set("Content-Type", ct)
		h.Set("Accept-Ranges", "bytes")
		h.Set("Cache-Control", "no-store")
		if v := resp.Header.Get("Content-Length"); v != "" {
			h.Set("Content-Length", v)
		}
		if v := resp.Header.Get("Content-Range"); v != "" {
			h.Set("Content-Range", v)
		}
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, resp.Body)
		resp.Body.Close()
		return nil
	}
	if lastErr == nil {
		lastErr = errors.New("no available bilibili stream url")
	}
	return lastErr
}
