package parse

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
)

type Pipixia struct{ baseParser }

func NewPipixia(o Options) *Pipixia { return &Pipixia{newBase(o)} }
func (p *Pipixia) Parse(ctx context.Context, input string) Response {
	raw := shareURL(input)
	if x, e := p.resolve(ctx, raw); e == nil {
		raw = x
	}
	m := regexp.MustCompile(`item/([0-9]+)`).FindStringSubmatch(raw)
	if len(m) < 2 {
		return fail(400, "无法提取皮皮虾作品 ID")
	}
	api := "https://h5.pipix.com/bds/cell/cell_h5_comment/?count=5&aid=1319&app_name=super&cell_id=" + url.QueryEscape(m[1])
	data, _, e := p.request(ctx, http.MethodGet, api, nil, nil)
	if e != nil {
		return fail(500, e)
	}
	j, e := decode(data)
	if e != nil {
		return fail(500, e)
	}
	item := findMap(j, func(x map[string]any) bool { return x["video"] != nil && (x["text"] != nil || x["content"] != nil) })
	if item == nil {
		return fail(404, "未找到皮皮虾作品")
	}
	video := sm(item["video"])
	u := urlList(video["video_high"])
	if u == "" {
		u = urlList(video["video_download"])
	}
	r := emptyResult()
	r.Type = "video"
	r.Title = ss(item["content"])
	if r.Title == "" {
		r.Title = ss(item["text"])
	}
	r.Desc = r.Title
	r.URL = strptr(u)
	r.Cover = urlList(video["cover"])
	r.VideoID = m[1]
	author := sm(item["author"])
	r.Author = Author{ss(author["name"]), ss(author["id"]), urlList(author["avatar"])}
	r.Extra = item
	return ok(r)
}
