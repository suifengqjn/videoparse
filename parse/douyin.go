package parse

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

type Douyin struct{ baseParser }

func NewDouyin(o Options) *Douyin { return &Douyin{newBase(o)} }
func (d *Douyin) Parse(ctx context.Context, input string) Response {
	return d.withCloudFallback(ctx, input, d.parseLocal(ctx, input), "douyin")
}

func (d *Douyin) parseLocal(ctx context.Context, input string) Response {
	raw := shareURL(input)
	if raw == "" {
		raw = strings.TrimSpace(input)
	}
	if strings.Contains(raw, "v.douyin.com") {
		if x, e := d.resolve(ctx, raw); e == nil {
			raw = x
		}
	}
	id := regexp.MustCompile(`(?:video|note|slides)/([1-9][0-9]{15,19})`).FindStringSubmatch(raw)
	if len(id) < 2 {
		id = regexp.MustCompile(`\b([1-9][0-9]{15,19})\b`).FindStringSubmatch(raw)
	}
	if len(id) < 2 {
		return fail(400, "无法提取抖音作品 ID")
	}
	api := "https://api.amemv.com/aweme/v1/aweme/detail/?" + url.Values{"aweme_id": {id[1]}, "aid": {"1128"}, "version_code": {"330400"}}.Encode()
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
	return ok(d.format(detail, id[1]))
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
