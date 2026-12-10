package parse

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
)

type Pipigx struct{ baseParser }

func NewPipigx(o Options) *Pipigx { return &Pipigx{newBase(o)} }
func (p *Pipigx) Parse(ctx context.Context, input string) Response {
	return p.withCloudFallback(ctx, input, p.parseLocal(ctx, input), "pipigx")
}

func (p *Pipigx) parseLocal(ctx context.Context, input string) Response {
	raw := shareURL(input)
	if raw == "" {
		return fail(400, "缺少皮皮搞笑链接")
	}
	if x, e := p.resolve(ctx, raw); e == nil {
		raw = x
	}
	pid := regexp.MustCompile(`(?:post|detail)/([0-9]+)`).FindStringSubmatch(raw)
	mid := regexp.MustCompile(`[?&]mid=([^&]+)`).FindStringSubmatch(raw)
	if len(pid) < 2 {
		return fail(400, "无法提取作品 ID")
	}
	v := url.Values{"pid": {pid[1]}}
	if len(mid) > 1 {
		v.Set("mid", mid[1])
	}
	data, _, e := p.request(ctx, http.MethodPost, "https://h5.pipigx.com/ppapi/share/fetch_content", form(v), map[string]string{"Content-Type": "application/x-www-form-urlencoded", "Referer": raw})
	if e != nil {
		return fail(500, e)
	}
	j, e := decode(data)
	if e != nil {
		return fail(500, e)
	}
	item := findMap(j, func(x map[string]any) bool { return x["videos"] != nil })
	if item == nil {
		return fail(404, "未找到作品数据")
	}
	videos := sa(item["videos"])
	if len(videos) == 0 {
		return fail(404, "未找到视频")
	}
	video := sm(videos[0])
	r := emptyResult()
	r.Type = "video"
	r.Title = ss(item["content"])
	r.Desc = r.Title
	r.VideoID = pid[1]
	r.URL = strptr(ss(video["url"]))
	r.Cover = "https://file.ippzone.com/img/frame/id/" + ss(video["thumb"])
	r.Extra = item
	return ok(r)
}
