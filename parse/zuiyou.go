package parse

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
)

type Zuiyou struct{ baseParser }

func NewZuiyou(o Options) *Zuiyou { return &Zuiyou{newBase(o)} }
func (z *Zuiyou) Parse(ctx context.Context, input string) Response {
	return z.withCloudFallback(ctx, input, z.parseLocal(ctx, input), "zuiyou")
}

func (z *Zuiyou) parseLocal(ctx context.Context, input string) Response {
	raw := shareURL(input)
	if x, e := z.resolve(ctx, raw); e == nil {
		raw = x
	}
	m := regexp.MustCompile(`(?:post|detail)/([0-9]+)`).FindStringSubmatch(raw)
	if len(m) < 2 {
		q, _ := url.Parse(raw)
		id := q.Query().Get("pid")
		if id != "" {
			m = []string{"", id}
		}
	}
	if len(m) < 2 {
		return fail(400, "无法提取最右作品 ID")
	}
	body := form(url.Values{"pid": {m[1]}})
	data, _, e := z.request(ctx, http.MethodPost, "https://share.xiaochuankeji.cn/planck/share/post/detail_h5", body, map[string]string{"Content-Type": "application/x-www-form-urlencoded"})
	if e != nil {
		return fail(500, e)
	}
	j, e := decode(data)
	if e != nil {
		return fail(500, e)
	}
	post := findMap(j, func(x map[string]any) bool { return x["videos"] != nil && x["content"] != nil })
	if post == nil {
		return fail(404, "未找到最右作品")
	}
	videos := sm(post["videos"])
	videoURL := ""
	for _, v := range videos {
		x := sm(v)
		if u := ss(x["url"]); u != "" {
			videoURL = u
			break
		}
	}
	r := emptyResult()
	r.Type = "video"
	r.Title = ss(post["content"])
	r.Desc = r.Title
	r.URL = strptr(videoURL)
	r.VideoID = m[1]
	r.Cover = urlList(post["imgs"])
	member := sm(post["member"])
	r.Author = Author{ss(member["name"]), ss(member["id"]), urlList(member["avatar_urls"])}
	r.Extra = post
	return ok(r)
}
