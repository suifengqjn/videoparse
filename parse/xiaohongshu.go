package parse

import (
	"context"
	"encoding/json"
	"html"
	"net/http"
	"regexp"
	"strings"
)

type Xiaohongshu struct{ baseParser }

func NewXiaohongshu(o Options) *Xiaohongshu { return &Xiaohongshu{newBase(o)} }
func (x *Xiaohongshu) Parse(ctx context.Context, input string) Response {
	return x.withCloudFallback(ctx, input, x.parseLocal(ctx, input), "toutiao")
}

func (x *Xiaohongshu) parseLocal(ctx context.Context, input string) Response {
	raw := shareURL(input)
	if raw == "" {
		return fail(400, "缺少小红书链接")
	}
	if strings.Contains(raw, "xhslink.com") {
		if u, e := x.resolve(ctx, raw); e == nil {
			raw = u
		}
	}
	data, _, e := x.request(ctx, http.MethodGet, raw, nil, map[string]string{"Referer": "https://www.xiaohongshu.com/"})
	if e != nil {
		return fail(500, e)
	}
	body := html.UnescapeString(string(data))
	id := ""
	if m := regexp.MustCompile(`(?:item|explore|discovery/item)/([0-9a-fA-F]+)`).FindStringSubmatch(raw); len(m) > 1 {
		id = m[1]
	}
	var root any
	for _, re := range []*regexp.Regexp{regexp.MustCompile(`(?s)<script[^>]+id="__INITIAL_STATE__"[^>]*>(.*?)</script>`), regexp.MustCompile(`(?s)window\.__INITIAL_STATE__\s*=\s*(\{.*?\})\s*</script>`)} {
		m := re.FindStringSubmatch(body)
		if len(m) > 1 && json.Unmarshal([]byte(strings.ReplaceAll(m[1], "undefined", "null")), &root) == nil {
			break
		}
	}
	note := findMap(root, func(m map[string]any) bool { return m["noteId"] != nil && (m["imageList"] != nil || m["video"] != nil) })
	if note == nil {
		return fail(404, "页面中未找到小红书作品数据")
	}
	if id == "" {
		id = ss(note["noteId"])
	}
	r := emptyResult()
	r.Title = ss(note["title"])
	r.Desc = ss(note["desc"])
	r.VideoID = id
	r.CreateTime = si(note["time"])
	if r.CreateTime > 1e12 {
		r.CreateTime /= 1000
	}
	r.PublishTime = publish(r.CreateTime)
	u := sm(note["user"])
	r.Author = Author{ss(u["nickname"]), ss(u["userId"]), ss(u["avatar"])}
	r.Cover = ss(path(note, "cover", "urlDefault"))
	images := sa(note["imageList"])
	for _, v := range images {
		im := sm(v)
		iu := ss(im["urlDefault"])
		if iu == "" {
			iu = ss(im["urlPre"])
		}
		if iu == "" {
			iu = urlList(im)
		}
		r.Images = append(r.Images, iu)
		live := ss(path(im, "livePhoto", "media", "stream", "h264"))
		if live != "" {
			r.LivePhoto = append(r.LivePhoto, LivePhoto{iu, live})
		}
	}
	streams := append(sa(path(note, "video", "media", "stream", "h265")), sa(path(note, "video", "media", "stream", "h264"))...)
	best := ""
	var rate int64
	for _, v := range streams {
		s := sm(v)
		u := ss(s["masterUrl"])
		br := si(s["avgBitrate"])
		if u != "" && br >= rate {
			best = u
			rate = br
		}
	}
	if best != "" {
		r.Type = "video"
		r.URL = strptr(best)
		r.Images = []string{}
		r.Duration = floatptr(sf(path(note, "video", "media", "videoDuration")) / 1000)
	} else if len(r.LivePhoto) > 0 {
		r.Type = "live"
	} else {
		r.Type = "image"
	}
	if r.Cover == "" && len(r.Images) > 0 {
		r.Cover = r.Images[0]
	}
	return ok(r)
}
