package parse

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

type Weibo struct{ baseParser }

func NewWeibo(o Options) *Weibo { return &Weibo{newBase(o)} }
func (w *Weibo) Parse(ctx context.Context, input string) Response {
	return w.withCloudFallback(ctx, input, w.parseLocal(ctx, input), "weibo")
}

func (w *Weibo) parseLocal(ctx context.Context, input string) Response {
	raw := shareURL(input)
	if strings.Contains(raw, "weibo.cn") {
		if x, e := w.resolve(ctx, raw); e == nil {
			raw = x
		}
	}
	var id string
	for _, re := range []string{`show/([^/?]+)`, `fid=([^&]+)`, `(\d+:\d+)`} {
		m := regexp.MustCompile(re).FindStringSubmatch(raw)
		if len(m) > 1 {
			id = m[1]
			break
		}
	}
	if id == "" {
		return fail(400, "无法提取微博视频 ID")
	}
	page := "/tv/show/" + id
	api := "https://weibo.com/tv/api/component?page=" + url.QueryEscape(page)
	body := form(url.Values{"data": {`{"Component_Play_Playinfo":{"oid":"` + id + `"}}`}})
	data, _, e := w.request(ctx, http.MethodPost, api, body, map[string]string{"Content-Type": "application/x-www-form-urlencoded", "Referer": "https://weibo.com/tv/show/" + id})
	if e != nil {
		return fail(500, e)
	}
	j, e := decode(data)
	if e != nil {
		return fail(500, e)
	}
	v := sm(path(j, "data", "Component_Play_Playinfo"))
	if len(v) == 0 {
		return fail(404, "未找到微博视频")
	}
	urls := sm(v["urls"])
	keys := make([]string, 0, len(urls))
	for k := range urls {
		keys = append(keys, k)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(keys)))
	main := ""
	var backups []VideoBackup
	for _, k := range keys {
		u := ss(urls[k])
		if strings.HasPrefix(u, "//") {
			u = "https:" + u
		}
		if main == "" {
			main = u
		} else if u != "" {
			backups = append(backups, VideoBackup{Quality: k, URL: u})
		}
	}
	r := emptyResult()
	r.Type = "video"
	r.Title = ss(v["title"])
	r.Desc = r.Title
	r.URL = strptr(main)
	r.VideoBackup = backups
	r.VideoID = id
	r.Cover = https(ss(v["cover_image"]))
	r.Duration = floatptr(sf(v["duration_time"]))
	r.Author = Author{ss(v["author"]), ss(v["author_id"]), https(ss(v["avatar"]))}
	r.Extra = v
	return ok(r)
}
func https(s string) string {
	if strings.HasPrefix(s, "//") {
		return "https:" + s
	}
	return strings.Replace(s, "http://", "https://", 1)
}
