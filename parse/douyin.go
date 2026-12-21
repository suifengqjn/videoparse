package parse

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
)

const douyinShareUA = "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 Version/17.0 Mobile/15E148 Safari/604.1"

var (
	douyinSharePath = regexp.MustCompile(`/(video|note|slides)/([1-9][0-9]{15,19})(?:/|$)`)
	douyinWorkID    = regexp.MustCompile(`^[1-9][0-9]{15,19}$`)
	douyinRouter    = regexp.MustCompile(`window\._ROUTER_DATA\s*=\s*`)
)

type Douyin struct{ baseParser }

func NewDouyin(o Options) *Douyin { return &Douyin{newBase(o)} }
func (d *Douyin) Parse(ctx context.Context, input string) Response {
	return d.withCloudFallback(ctx, input, d.parseLocal(ctx, input), "douyin")
}

func (d *Douyin) parseLocal(ctx context.Context, input string) Response {
	raw, _, _ := selectLink(input, Options{})
	if raw == "" {
		raw = strings.TrimSpace(input)
	}
	shareCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	u, _ := url.Parse(raw)
	if u != nil && strings.EqualFold(u.Hostname(), "v.douyin.com") {
		page, resp, err := d.request(shareCtx, http.MethodGet, raw, nil, map[string]string{"User-Agent": douyinShareUA})
		if resp != nil {
			raw = resp.Request.URL.String()
			_, id := douyinWork(raw)
			if err == nil && id != "" {
				if result, ok := d.parseSharePage(page, id); ok {
					return result
				}
			}
		}
	}
	kind, id := douyinWork(raw)
	if id == "" {
		return fail(400, "无法提取抖音作品 ID")
	}
	page, _, err := d.request(shareCtx, http.MethodGet, "https://www.iesdouyin.com/share/"+kind+"/"+id+"/", nil, map[string]string{"User-Agent": douyinShareUA})
	if err == nil {
		if result, ok := d.parseSharePage(page, id); ok {
			return result
		}
	}
	api := "https://api.amemv.com/aweme/v1/aweme/detail/?" + url.Values{"aweme_id": {id}, "aid": {"1128"}, "version_code": {"330400"}}.Encode()
	data, _, e := d.request(ctx, http.MethodGet, api, nil, map[string]string{"Accept": "application/json"})
	if e != nil {
		return fail(500, e)
	}
	m, e := decode(data)
	if e != nil {
		return fail(500, e)
	}
	detail := sm(m["aweme_detail"])
	if len(detail) == 0 {
		return fail(404, "详情接口未返回作品数据")
	}
	return ok(d.format(detail, id))
}

func douyinWork(raw string) (kind, id string) {
	if douyinWorkID.MatchString(raw) {
		return "video", raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", ""
	}
	if match := douyinSharePath.FindStringSubmatch(u.Path); match != nil {
		return match[1], match[2]
	}
	for _, key := range []string{"modal_id", "aweme_id", "item_id"} {
		if id := u.Query().Get(key); douyinWorkID.MatchString(id) {
			return "video", id
		}
	}
	return "", ""
}

func (d *Douyin) parseSharePage(page []byte, id string) (Response, bool) {
	marker := douyinRouter.FindIndex(page)
	if marker == nil {
		return Response{}, false
	}
	decoder := json.NewDecoder(strings.NewReader(string(page[marker[1]:])))
	decoder.UseNumber()
	var state map[string]any
	if err := decoder.Decode(&state); err != nil {
		return Response{}, false
	}
	for _, loader := range sm(state["loaderData"]) {
		for _, item := range sa(path(sm(loader), "videoInfoRes", "item_list")) {
			detail := sm(item)
			if ss(detail["aweme_id"]) != id {
				continue
			}
			result := d.format(detail, id)
			if result.URL != nil {
				raw := *result.URL
				if playback, err := url.Parse(raw); err == nil &&
					playback.Hostname() == "aweme.snssdk.com" && playback.Path == "/aweme/v1/playwm/" {
					query := playback.Query()
					if videoID := query.Get("video_id"); videoID != "" {
						params := url.Values{"video_id": {videoID}, "ratio": {query.Get("ratio")}, "line": {"0"}}
						result.URL = strptr("https://www.iesdouyin.com/aweme/v1/play/?" + params.Encode())
					}
				}
			}
			if hasMedia(&result) {
				return ok(result), true
			}
		}
	}
	return Response{}, false
}
func (d *Douyin) format(a map[string]any, id string) Result {
	r := emptyResult()
	r.Desc = ss(a["desc"])
	r.Title = r.Desc
	r.CreateTime = si(a["create_time"])
	r.PublishTime = publish(r.CreateTime)
	u := sm(a["author"])
	r.Author = Author{ss(u["nickname"]), ss(u["uid"]), urlList(u["avatar_thumb"])}
	r.VideoID = id
	m := sm(a["music"])
	if len(m) > 0 {
		r.Music = &Music{ss(m["title"]), ss(m["author"]), urlList(m["play_url"]), urlList(m["cover_hd"])}
	}
	imgs := sa(a["images"])
	if len(imgs) > 0 {
		r.Type = "image"
		for _, v := range imgs {
			x := sm(v)
			img := urlList(x)
			if img == "" {
				img = urlList(x["download_url_list"])
			}
			if img != "" {
				r.Images = append(r.Images, img)
			}
			vi := sm(x["video"])
			vu := urlList(vi["play_addr"])
			if vu != "" {
				r.LivePhoto = append(r.LivePhoto, LivePhoto{img, ensureMP4(vu)})
			}
		}
		if len(r.LivePhoto) > 0 {
			r.Type = "live"
		}
		if len(r.Images) > 0 {
			r.Cover = r.Images[0]
		}
		return r
	}
	r.Type = "video"
	v := sm(a["video"])
	r.Duration = floatptr(sf(v["duration"]) / 1000)
	r.Cover = urlList(v["origin_cover"])
	if r.Cover == "" {
		r.Cover = urlList(v["cover"])
	}
	type candidate struct {
		url     string
		br      int64
		w, h    int
		quality string
	}
	var cs []candidate
	for _, x := range sa(v["bit_rate"]) {
		b := sm(x)
		p := sm(b["play_addr"])
		u := urlList(p)
		if u != "" {
			cs = append(cs, candidate{u, si(b["bit_rate"]), int(si(p["width"])), int(si(p["height"])), ss(b["gear_name"])})
		}
	}
	if len(cs) == 0 {
		u := urlList(v["play_addr"])
		if u != "" {
			cs = append(cs, candidate{url: u})
		}
	}
	sort.Slice(cs, func(i, j int) bool { return cs[i].br > cs[j].br })
	if len(cs) > 0 {
		r.URL = strptr(ensureMP4(cs[0].url))
		r.Quality = cs[0].quality
		for _, c := range cs[1:] {
			r.VideoBackup = append(r.VideoBackup, VideoBackup{Quality: c.quality, URL: ensureMP4(c.url), BitRate: c.br, Width: c.w, Height: c.h, Format: "mp4"})
		}
	}
	return r
}
func ensureMP4(s string) string {
	if s == "" || strings.Contains(s, "mime_type=") {
		return s
	}
	sep := "?"
	if strings.Contains(s, "?") {
		sep = "&"
	}
	return s + sep + "mime_type=video_mp4"
}
