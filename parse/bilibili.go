package parse

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

type Bilibili struct{ baseParser }

func NewBilibili(o Options) *Bilibili { return &Bilibili{newBase(o)} }
func (b *Bilibili) Parse(ctx context.Context, input string) Response {
	return b.withCloudFallback(ctx, input, b.parseLocal(ctx, input), "bilibili")
}

func (b *Bilibili) parseLocal(ctx context.Context, input string) Response {
	raw := shareURL(input)
	if strings.Contains(raw, "b23.tv") {
		if x, e := b.resolve(ctx, raw); e == nil {
			raw = x
		}
	}
	mm := regexp.MustCompile(`(?i)(BV[0-9A-Za-z]+)`).FindStringSubmatch(raw)
	if len(mm) < 2 {
		return fail(400, "无法提取 BV 号")
	}
	id := mm[1]
	data, _, e := b.request(ctx, http.MethodGet, "https://api.bilibili.com/x/web-interface/view?bvid="+url.QueryEscape(id), nil, map[string]string{"Referer": "https://www.bilibili.com/"})
	if e != nil {
		return fail(500, e)
	}
	j, e := decode(data)
	if e != nil {
		return fail(500, e)
	}
	v := sm(j["data"])
	if len(v) == 0 {
		return fail(404, "未找到视频")
	}
	pages := sa(v["pages"])
	if len(pages) == 0 {
		return fail(404, "视频没有分P数据")
	}
	p := sm(pages[0])
	cid := ss(p["cid"])
	playURL := fmt.Sprintf("https://api.bilibili.com/x/player/playurl?otype=json&fnver=0&fnval=3&qn=112&bvid=%s&cid=%s&platform=html5&high_quality=1", url.QueryEscape(id), url.QueryEscape(cid))
	pd, _, e := b.request(ctx, http.MethodGet, playURL, nil, map[string]string{"Referer": "https://www.bilibili.com/"})
	if e != nil {
		return fail(500, e)
	}
	pj, _ := decode(pd)
	durl := sa(path(pj, "data", "durl"))
	video := ""
	if len(durl) > 0 {
		video = ss(sm(durl[0])["url"])
	}
	r := emptyResult()
	r.Type = "video"
	r.Title = ss(v["title"])
	r.Desc = ss(v["desc"])
	r.Cover = ss(v["pic"])
	r.URL = strptr(video)
	r.VideoID = id
	r.Duration = floatptr(sf(v["duration"]))
	r.CreateTime = si(v["pubdate"])
	r.PublishTime = publish(r.CreateTime)
	owner := sm(v["owner"])
	r.Author = Author{ss(owner["name"]), ss(owner["mid"]), ss(owner["face"])}
	r.Extra["cid"] = cid
	r.Extra["pages"] = pages
	return ok(r)
}
