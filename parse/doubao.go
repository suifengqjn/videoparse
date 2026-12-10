package parse

import (
	"context"
	"net/http"
	"net/url"
	"strings"
)

type Doubao struct{ baseParser }

func NewDoubao(o Options) *Doubao { return &Doubao{newBase(o)} }
func (d *Doubao) Parse(ctx context.Context, input string) Response {
	result := d.parseLocal(ctx, input)
	link, _, _ := selectLink(input, Options{})
	if u, err := url.Parse(link); err == nil && (u.Path == "/video-sharing" || u.Query().Get("video_id") != "") {
		return d.withCloudFallback(ctx, input, result, "dbvideos")
	}
	return d.withCloudFallback(ctx, input, result, "dbduihua", "dbvideos")
}

func (d *Doubao) parseLocal(ctx context.Context, input string) Response {
	raw := shareURL(input)
	if x, e := d.resolve(ctx, raw); e == nil {
		raw = x
	}
	u, e := url.Parse(raw)
	if e != nil {
		return fail(400, e)
	}
	shareID, videoID := u.Query().Get("share_id"), u.Query().Get("video_id")
	if shareID == "" || videoID == "" {
		return fail(400, "链接缺少 share_id 或 video_id")
	}
	api := "https://www.doubao.com/creativity/share/get_video_share_info?version_code=20800&language=zh-CN&device_platform=web&aid=497858&real_aid=497858"
	payload := map[string]any{"share_id": shareID, "vid": videoID, "source_type": "mobile"}
	data, _, e := d.request(ctx, http.MethodPost, api, payload, map[string]string{"Content-Type": "application/json", "Origin": "https://www.doubao.com", "Referer": raw})
	if e != nil {
		return fail(500, e)
	}
	j, e := decode(data)
	if e != nil {
		return fail(500, e)
	}
	info := findMap(j, func(x map[string]any) bool { return x["video_url"] != nil || x["download_url"] != nil })
	if info == nil {
		return fail(404, "未找到豆包视频")
	}
	video := ss(info["video_url"])
	if video == "" {
		video = ss(info["download_url"])
	}
	r := emptyResult()
	r.Type = "video"
	r.Title = ss(info["title"])
	r.Desc = ss(info["description"])
	r.URL = strptr(strings.Replace(video, "watermark=1", "watermark=0", 1))
	r.VideoID = videoID
	r.Cover = ss(info["cover_url"])
	r.Extra = info
	return ok(r)
}
