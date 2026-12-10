package parse

import (
	"context"
	"net/http"
	"regexp"
)

type Jimeng struct{ baseParser }

func NewJimeng(o Options) *Jimeng { return &Jimeng{newBase(o)} }
func (j *Jimeng) Parse(ctx context.Context, input string) Response {
	return j.withCloudFallback(ctx, input, j.parseLocal(ctx, input), "jimengai")
}

func (j *Jimeng) parseLocal(ctx context.Context, input string) Response {
	raw := shareURL(input)
	if raw == "" {
		raw = input
	}
	if x, e := j.resolve(ctx, raw); e == nil {
		raw = x
	}
	id := ""
	for _, re := range []string{`published_item_id=([0-9]+)`, `item_id=([0-9]+)`, `/(\d{16,})(?:[/?#]|$)`} {
		m := regexp.MustCompile(re).FindStringSubmatch(raw)
		if len(m) > 1 {
			id = m[1]
			break
		}
	}
	if id == "" && regexp.MustCompile(`^\d{16,}$`).MatchString(input) {
		id = input
	}
	if id == "" {
		return fail(400, "无法提取即梦作品 ID")
	}
	data, _, e := j.request(ctx, http.MethodPost, "https://jimeng.jianying.com/mweb/v1/get_item_info", map[string]any{"published_item_id": id}, map[string]string{"Content-Type": "application/json", "Origin": "https://jimeng.jianying.com", "Referer": raw})
	if e != nil {
		return fail(500, e)
	}
	root, e := decode(data)
	if e != nil {
		return fail(500, e)
	}
	detail := findMap(root, func(x map[string]any) bool { return x["common"] != nil && x["video"] != nil })
	if detail == nil {
		return fail(404, "未找到即梦作品")
	}
	common := sm(detail["common"])
	video := sm(detail["video"])
	trans := sm(video["transcoded_video"])
	origin := sm(trans["origin"])
	main := ss(origin["video_url"])
	if main == "" {
		main = ss(path(video, "origin_video", "video_url"))
	}
	r := emptyResult()
	r.Type = "video"
	r.Title = ss(common["title"])
	r.Desc = ss(common["description"])
	r.URL = strptr(https(main))
	r.Quality = "origin"
	r.VideoID = id
	r.Cover = https(ss(common["cover_url"]))
	r.Duration = floatptr(sf(video["duration_ms"]) / 1000)
	r.CreateTime = si(common["publish_time"])
	if r.CreateTime > 1e12 {
		r.CreateTime /= 1000
	}
	r.PublishTime = publish(r.CreateTime)
	author := sm(common["author"])
	r.Author = Author{ss(author["name"]), ss(author["user_id"]), ss(author["avatar_url"])}
	for k, v := range trans {
		if k == "origin" {
			continue
		}
		x := sm(v)
		if u := ss(x["video_url"]); u != "" {
			r.VideoBackup = append(r.VideoBackup, VideoBackup{Label: k, Quality: k, URL: https(u), Width: int(si(x["width"])), Height: int(si(x["height"]))})
		}
	}
	r.Extra = detail
	return ok(r)
}
