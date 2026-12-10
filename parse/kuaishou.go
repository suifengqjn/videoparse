package parse

import (
	"context"
	"encoding/json"
	"html"
	"net/http"
	"regexp"
	"strings"
)

type Kuaishou struct{ baseParser }

func NewKuaishou(o Options) *Kuaishou { return &Kuaishou{newBase(o)} }
func (k *Kuaishou) Parse(ctx context.Context, input string) Response {
	return k.withCloudFallback(ctx, input, k.parseLocal(ctx, input), "ksjx")
}

func (k *Kuaishou) parseLocal(ctx context.Context, input string) Response {
	raw := shareURL(input)
	if raw == "" {
		return fail(400, "缺少快手链接")
	}
	if x, e := k.resolve(ctx, raw); e == nil {
		raw = x
	}
	data, _, e := k.request(ctx, http.MethodGet, raw, nil, nil)
	if e != nil {
		return fail(500, e)
	}
	text := string(data)
	re := regexp.MustCompile(`(?s)window\.__INITIAL_STATE__\s*=\s*(\{.*?\})\s*;\s*(?:\(function|window\.)`)
	m := re.FindStringSubmatch(text)
	if len(m) < 2 {
		return fail(404, "页面中未找到快手作品数据")
	}
	var state map[string]any
	if json.Unmarshal([]byte(html.UnescapeString(m[1])), &state) != nil {
		return fail(500, "快手页面数据解析失败")
	}
	photo := findMap(state, func(x map[string]any) bool {
		return x["caption"] != nil && (x["mainMvUrls"] != nil || x["photoType"] != nil || x["ext_params"] != nil)
	})
	if photo == nil {
		return fail(404, "未找到快手媒体数据")
	}
	r := emptyResult()
	r.Title = ss(photo["caption"])
	r.Desc = r.Title
	r.Author = Author{ss(photo["userName"]), ss(photo["userId"]), ss(photo["headUrl"])}
	r.CreateTime = si(photo["timestamp"])
	if r.CreateTime > 1e12 {
		r.CreateTime /= 1000
	}
	r.PublishTime = publish(r.CreateTime)
	r.Cover = urlList(firstMap(photo["coverUrls"]))
	atlas := sa(path(photo, "ext_params", "atlas", "list"))
	if len(atlas) > 0 {
		r.Type = "image"
		for _, x := range atlas {
			s := ss(x)
			if s != "" && !strings.HasPrefix(s, "http") {
				s = "https://tx2.a.yximgs.com/" + strings.TrimPrefix(s, "/")
			}
			r.Images = append(r.Images, s)
		}
		return ok(r)
	}
	r.Type = "video"
	mv := sa(photo["mainMvUrls"])
	video := urlList(firstMap(mv))
	if video == "" {
		video = ss(path(photo, "manifest", "adaptationSet"))
	}
	r.URL = strptr(video)
	return ok(r)
}
func firstMap(v any) any {
	a := sa(v)
	if len(a) > 0 {
		return a[0]
	}
	return nil
}
func findMap(v any, p func(map[string]any) bool) map[string]any {
	switch x := v.(type) {
	case map[string]any:
		if p(x) {
			return x
		}
		for _, v := range x {
			if z := findMap(v, p); z != nil {
				return z
			}
		}
	case []any:
		for _, v := range x {
			if z := findMap(v, p); z != nil {
				return z
			}
		}
	}
	return nil
}
