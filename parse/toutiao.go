package parse

import (
	"context"
	"encoding/json"
	"html"
	"net/http"
	"regexp"
)

type Toutiao struct{ baseParser }

func NewToutiao(o Options) *Toutiao { return &Toutiao{newBase(o)} }
func (t *Toutiao) Parse(ctx context.Context, input string) Response {
	return t.withCloudFallback(ctx, input, t.parseLocal(ctx, input), "toutiao")
}

func (t *Toutiao) parseLocal(ctx context.Context, input string) Response {
	raw := shareURL(input)
	if raw == "" {
		return fail(400, "缺少头条链接")
	}
	if x, e := t.resolve(ctx, raw); e == nil {
		raw = x
	}
	m := regexp.MustCompile(`(?:video/)?([0-9]{10,})`).FindStringSubmatch(raw)
	if len(m) < 2 {
		return fail(400, "无法提取头条视频 ID")
	}
	data, _, e := t.request(ctx, http.MethodGet, "https://www.toutiao.com/video/"+m[1], nil, map[string]string{"Referer": "https://www.toutiao.com/"})
	if e != nil {
		return fail(500, e)
	}
	body := html.UnescapeString(string(data))
	var root any
	patterns := []*regexp.Regexp{regexp.MustCompile(`(?s)<script[^>]*id="RENDER_DATA"[^>]*>(.*?)</script>`), regexp.MustCompile(`(?s)window\._SSR_HYDRATED_DATA\s*=\s*(\{.*?\})\s*</script>`)}
	for _, re := range patterns {
		x := re.FindStringSubmatch(body)
		if len(x) > 1 && json.Unmarshal([]byte(x[1]), &root) == nil {
			break
		}
	}
	item := findMap(root, func(x map[string]any) bool { return x["itemId"] != nil && x["initialVideo"] != nil })
	if item == nil {
		return fail(404, "无法提取头条视频数据")
	}
	list := sa(path(item, "initialVideo", "videoPlayInfo", "video_list"))
	video := ""
	if len(list) > 0 {
		video = ss(sm(list[len(list)-1])["main_url"])
	}
	r := emptyResult()
	r.Type = "video"
	r.VideoID = ss(item["itemId"])
	r.Title = ss(item["title"])
	r.Desc = r.Title
	r.URL = strptr(video)
	cell := sm(path(item, "initialVideo", "itemCell"))
	r.Cover = ss(cell["posterUrl"])
	r.Extra = item
	return ok(r)
}
