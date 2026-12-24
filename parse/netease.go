package parse

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const neteaseCloudRoute = "163_music?type=json&level=standard"

type Netease struct{ baseParser }

func NewNetease(o Options) *Netease { return &Netease{newBase(o)} }
func (n *Netease) Parse(ctx context.Context, input string) Response {
	return n.withCloudFallback(ctx, input, n.parseLocal(ctx, input), neteaseCloudRoute)
}

func (n *Netease) parseLocal(ctx context.Context, input string) Response {
	raw := shareURL(input)
	if raw == "" {
		raw = input
	}
	if u, err := url.Parse(raw); err == nil && (u.Hostname() == "163cn.tv" || strings.HasSuffix(u.Hostname(), ".163cn.tv")) {
		if resolved, err := n.resolve(ctx, raw); err == nil {
			raw = resolved
		}
	}
	m := regexp.MustCompile(`(?:[?&]id=|/song/)([0-9]+)`).FindStringSubmatch(raw)
	if len(m) < 2 {
		return fail(400, "无法提取网易云歌曲 ID")
	}
	audio := "https://music.163.com/song/media/outer/url?id=" + m[1] + ".mp3"
	audio = n.playableAudio(ctx, audio)
	if audio == "" {
		return fail(404, "网易云未返回可下载的音频")
	}
	api := "https://music.163.com/api/song/detail/?ids=[" + url.QueryEscape(m[1]) + "]"
	data, _, e := n.request(ctx, http.MethodGet, api, nil, map[string]string{"Referer": "https://music.163.com/"})
	if e != nil {
		return fail(500, e)
	}
	root, e := decode(data)
	if e != nil {
		return fail(500, e)
	}
	songs := sa(root["songs"])
	if len(songs) == 0 {
		return fail(404, "未找到歌曲")
	}
	song := sm(songs[0])
	r := emptyResult()
	r.Type = "video"
	r.Title = ss(song["name"])
	r.VideoID = m[1]
	r.Cover = ss(path(song, "album", "picUrl"))
	artists := sa(song["artists"])
	if len(artists) > 0 {
		r.Author.Name = ss(sm(artists[0])["name"])
	}
	r.URL = strptr(audio)
	r.Music = &Music{Title: r.Title, Author: r.Author.Name, URL: audio, Cover: r.Cover}
	return ok(r)
}

func (b baseParser) playableAudio(ctx context.Context, link string) string {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", b.ua)
	req.Header.Set("Range", "bytes=0-0")
	resp, err := b.client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		return ""
	}
	contentType := resp.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "audio/") || strings.HasPrefix(contentType, "application/octet-stream") {
		return resp.Request.URL.String()
	}
	return ""
}
