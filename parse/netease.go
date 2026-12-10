package parse

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
)

type Netease struct{ baseParser }

func NewNetease(o Options) *Netease { return &Netease{newBase(o)} }
func (n *Netease) Parse(ctx context.Context, input string) Response {
	return n.withCloudFallback(ctx, input, n.parseLocal(ctx, input), "163_music?type=json")
}

func (n *Netease) parseLocal(ctx context.Context, input string) Response {
	raw := shareURL(input)
	if raw == "" {
		raw = input
	}
	if x, e := n.resolve(ctx, raw); e == nil {
		raw = x
	}
	m := regexp.MustCompile(`(?:id=|song/)([0-9]+)`).FindStringSubmatch(raw)
	if len(m) < 2 {
		return fail(400, "无法提取网易云歌曲 ID")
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
	audio := "https://music.163.com/song/media/outer/url?id=" + m[1] + ".mp3"
	r.URL = strptr(audio)
	r.Music = &Music{Title: r.Title, Author: r.Author.Name, URL: audio, Cover: r.Cover}
	return ok(r)
}
