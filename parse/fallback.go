package parse

import (
	"context"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
)

const cloudBaseURL = "https://api-new.ifphp.com/api/"

var cloudKeyExample = regexp.MustCompile(`(?i)X-API-Key:[\t ]*([^\s'` + "`" + `"]+)`)

type cloudLinkParser struct {
	baseParser
	route string
}

func (p cloudLinkParser) Parse(ctx context.Context, input string) Response {
	link := ExtractShareURL(input)
	if link == "" {
		return fail(400, "没有找到有效的分享链接")
	}
	return p.parseCloud(ctx, link, p.route)
}

func cloudAPIKey() string {
	if key := strings.TrimSpace(os.Getenv("BUGPK_API_KEY")); key != "" {
		return key
	}
	if data, err := os.ReadFile("api.md"); err == nil {
		if match := cloudKeyExample.FindSubmatch(data); len(match) > 1 {
			return string(match[1])
		}
	}
	return ""
}

func parseFallback(ctx context.Context, link string, options Options) Response {
	return newBase(options).parseCloud(ctx, link, "svparse")
}

func (b baseParser) withCloudFallback(ctx context.Context, input string, local Response, routes ...string) Response {
	if local.Code == 200 && hasMedia(local.Data) {
		return local
	}
	link, _, _ := selectLink(input, Options{})
	if link == "" {
		return local
	}
	for _, route := range routes {
		if ctx.Err() != nil {
			break
		}
		local = b.parseCloud(ctx, link, route)
		if local.Code == 200 {
			break
		}
	}
	return local
}

func (b baseParser) parseCloud(ctx context.Context, link, route string) Response {
	key := cloudAPIKey()
	if key == "" {
		return fail(503, "云端解析需要 BUGPK_API_KEY，或在项目目录提供 api.md")
	}
	b.cookie = ""
	// Do not forward the API key if the service redirects elsewhere.
	client := *b.client
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	b.client = &client
	endpoint, err := url.Parse(cloudBaseURL + route)
	if err != nil {
		return fail(500, "备用解析接口配置无效")
	}
	query := endpoint.Query()
	query.Set("url", link)
	endpoint.RawQuery = query.Encode()
	data, _, requestErr := b.request(ctx, http.MethodGet, endpoint.String(), nil, map[string]string{
		"Accept": "application/json", "X-API-Key": key,
	})
	payload, decodeErr := decode(data)
	if decodeErr != nil {
		if requestErr != nil {
			return fail(502, "备用解析接口请求失败")
		}
		return fail(502, "备用解析接口返回了无效数据")
	}
	code := si(payload["code"])
	if route == neteaseCloudRoute && code == 0 {
		code = si(payload["status"])
	}
	if code != 200 || requestErr != nil {
		for _, field := range []string{"msg", "message", "error"} {
			if msg := ss(payload[field]); msg != "" {
				return fail(502, "备用解析失败："+msg)
			}
		}
		return fail(502, "备用解析失败")
	}
	item := sm(payload["data"])
	if item == nil {
		item = payload
	}
	r := emptyResult()
	r.Title, r.Desc, r.Cover = ss(item["title"]), ss(item["desc"]), ss(item["cover"])
	r.Quality, r.VideoID = ss(item["quality"]), ss(item["video_id"])
	r.Duration = floatptr(sf(item["duration"]))
	r.Size, r.SizeLabel = si(item["size"]), ss(item["size_label"])
	r.CreateTime = si(item["create_time"])
	if r.CreateTime == 0 {
		r.CreateTime = si(item["time"])
	}
	if r.CreateTime >= 1e12 {
		r.CreateTime /= 1000
	}
	r.PublishTime = publish(r.CreateTime)
	if author := sm(item["author"]); author != nil {
		r.Author = Author{ss(author["name"]), ss(author["id"]), ss(author["avatar"])}
	} else {
		r.Author = Author{ss(item["author"]), ss(item["uid"]), ss(item["avatar"])}
	}
	if music := sm(item["music"]); music != nil {
		r.Music = &Music{ss(music["title"]), ss(music["author"]), ss(music["url"]), ss(music["cover"])}
	}
	images := sa(item["images"])
	if len(images) == 0 && route == "doubao" {
		images = sa(payload["images"])
		if len(images) == 0 {
			images = sa(payload["data"])
		}
	}
	for _, img := range images {
		for _, raw := range []string{ss(img), ss(path(sm(img), "url")), ss(path(sm(img), "image_url"))} {
			if validMediaURL(raw) {
				r.Images = append(r.Images, raw)
				break
			}
		}
	}
	for _, photo := range sa(item["live_photo"]) {
		pair := sm(photo)
		img, video := ss(pair["image"]), ss(pair["video"])
		if validMediaURL(img) && validMediaURL(video) {
			r.LivePhoto = append(r.LivePhoto, LivePhoto{img, video})
		}
	}
	play := sm(item["play_info"])
	for _, raw := range []string{ss(item["url"]), ss(item["video"]), ss(item["video_url"]), ss(item["music_url"]), ss(play["main"])} {
		if validMediaURL(raw) {
			r.URL = strptr(raw)
			break
		}
	}
	if play != nil {
		r.Cover, r.Quality = ss(play["poster_url"]), ss(play["definition"])
		r.Desc = ss(item["prompt"])
		r.Author = Author{Name: ss(path(item, "user_info", "nickname")), ID: ss(path(item, "user_info", "user_id"))}
	}
	if route == neteaseCloudRoute && r.URL != nil {
		audio := b.playableAudio(ctx, *r.URL)
		if audio == "" {
			return fail(404, "网易云和备用接口均未提供可下载的音频")
		}
		r.URL = strptr(audio)
		if r.Title == "" {
			r.Title = ss(item["name"])
		}
		if r.Author.Name == "" {
			r.Author.Name = ss(item["ar_name"])
		}
		if r.Cover == "" {
			r.Cover = ss(item["pic"])
		}
		r.Quality = ss(item["level"])
		r.Music = &Music{Title: r.Title, Author: r.Author.Name, URL: audio, Cover: r.Cover}
	}
	if route == "qishui" && r.URL != nil {
		r.Music = &Music{Title: r.Title, Author: r.Author.Name, URL: *r.URL, Cover: r.Cover}
	}
	switch {
	case len(r.LivePhoto) > 0:
		r.Type = "live"
	case len(r.Images) > 0 && (r.URL == nil || ss(item["type"]) == "image"):
		r.Type = "image"
	case r.URL != nil:
		r.Type = "video"
	default:
		return fail(404, "备用解析未找到可下载的媒体")
	}
	return ok(r)
}

func validMediaURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != ""
}

func hasMedia(r *Result) bool {
	if r == nil {
		return false
	}
	if r.URL != nil && validMediaURL(*r.URL) {
		return true
	}
	for _, image := range r.Images {
		if validMediaURL(image) {
			return true
		}
	}
	for _, photo := range r.LivePhoto {
		if validMediaURL(photo.Image) || validMediaURL(photo.Video) {
			return true
		}
	}
	return false
}
