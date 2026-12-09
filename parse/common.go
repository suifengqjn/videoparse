// Package parse provides platform-specific parsers for short-video share links.
package parse

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const defaultUA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131.0 Safari/537.36"

type Author struct {
	Name   string `json:"name"`
	ID     string `json:"id"`
	Avatar string `json:"avatar"`
}
type Music struct {
	Title  string `json:"title,omitempty"`
	Author string `json:"author,omitempty"`
	URL    string `json:"url,omitempty"`
	Cover  string `json:"cover,omitempty"`
}
type LivePhoto struct {
	Image string `json:"image"`
	Video string `json:"video"`
}
type VideoBackup struct {
	Label   string `json:"label,omitempty"`
	Quality string `json:"quality,omitempty"`
	URL     string `json:"url"`
	BitRate int64  `json:"bit_rate,omitempty"`
	Width   int    `json:"width,omitempty"`
	Height  int    `json:"height,omitempty"`
	Format  string `json:"format,omitempty"`
	Codec   string `json:"codec,omitempty"`
}
type Result struct {
	Type        string         `json:"type"`
	Title       string         `json:"title"`
	Desc        string         `json:"desc"`
	Author      Author         `json:"author"`
	Cover       string         `json:"cover"`
	URL         *string        `json:"url"`
	Quality     string         `json:"quality"`
	Duration    *float64       `json:"duration"`
	Size        int64          `json:"size"`
	SizeLabel   string         `json:"size_label"`
	CreateTime  int64          `json:"create_time"`
	PublishTime string         `json:"publish_time"`
	Images      []string       `json:"images"`
	LivePhoto   []LivePhoto    `json:"live_photo"`
	VideoBackup []VideoBackup  `json:"video_backup,omitempty"`
	Music       *Music         `json:"music,omitempty"`
	VideoID     string         `json:"video_id,omitempty"`
	Extra       map[string]any `json:"extra"`
}
type Response struct {
	Code int     `json:"code"`
	Msg  string  `json:"msg"`
	Data *Result `json:"data,omitempty"`
}
type Parser interface {
	Parse(context.Context, string) Response
}
type Options struct {
	Client    *http.Client
	Cookie    string
	UserAgent string
}
type baseParser struct {
	client     *http.Client
	cookie, ua string
}

func newBase(o Options) baseParser {
	c := o.Client
	if c == nil {
		c = &http.Client{Timeout: 20 * time.Second}
	}
	ua := o.UserAgent
	if ua == "" {
		ua = defaultUA
	}
	return baseParser{c, o.Cookie, ua}
}
func emptyResult() Result {
	return Result{Author: Author{}, Images: []string{}, LivePhoto: []LivePhoto{}, Extra: map[string]any{}}
}
func ok(r Result) Response            { return Response{200, "解析成功", &r} }
func fail(code int, err any) Response { return Response{Code: code, Msg: fmt.Sprint(err)} }
func (b baseParser) request(ctx context.Context, method, raw string, body any, headers map[string]string) ([]byte, *http.Response, error) {
	var rd io.Reader
	if body != nil {
		switch x := body.(type) {
		case string:
			rd = strings.NewReader(x)
		case []byte:
			rd = bytes.NewReader(x)
		default:
			v, e := json.Marshal(x)
			if e != nil {
				return nil, nil, e
			}
			rd = bytes.NewReader(v)
		}
	}
	req, e := http.NewRequestWithContext(ctx, method, raw, rd)
	if e != nil {
		return nil, nil, e
	}
	req.Header.Set("User-Agent", b.ua)
	if b.cookie != "" {
		req.Header.Set("Cookie", b.cookie)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, e := b.client.Do(req)
	if e != nil {
		return nil, nil, e
	}
	defer resp.Body.Close()
	data, e := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if e == nil && (resp.StatusCode < 200 || resp.StatusCode >= 400) {
		e = fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return data, resp, e
}
func (b baseParser) resolve(ctx context.Context, raw string) (string, error) {
	req, e := http.NewRequestWithContext(ctx, http.MethodHead, raw, nil)
	if e != nil {
		return "", e
	}
	req.Header.Set("User-Agent", b.ua)
	resp, e := b.client.Do(req)
	if e != nil {
		return "", e
	}
	resp.Body.Close()
	return resp.Request.URL.String(), nil
}
func shareURL(s string) string {
	return regexp.MustCompile(`https?://[^\s"'<>]+`).FindString(strings.TrimSpace(s))
}
func path(m map[string]any, keys ...string) any {
	var v any = m
	for _, k := range keys {
		x, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = x[k]
	}
	return v
}
func sm(v any) map[string]any { x, _ := v.(map[string]any); return x }
func sa(v any) []any          { x, _ := v.([]any); return x }
func ss(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case json.Number:
		return x.String()
	case float64:
		return strconv.FormatInt(int64(x), 10)
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	}
	return ""
}
func sf(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case json.Number:
		f, _ := x.Float64()
		return f
	case string:
		f, _ := strconv.ParseFloat(x, 64)
		return f
	}
	return 0
}
func si(v any) int64 { return int64(sf(v)) }
func firstString(v any) string {
	for _, x := range sa(v) {
		if s := ss(x); s != "" {
			return s
		}
	}
	return ""
}
func urlList(v any) string {
	m := sm(v)
	for _, k := range []string{"url_list", "urlList"} {
		if s := firstString(m[k]); s != "" {
			return s
		}
	}
	return ss(v)
}
func strptr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
func floatptr(v float64) *float64 {
	if v <= 0 {
		return nil
	}
	return &v
}
func publish(ts int64) string {
	if ts <= 0 {
		return ""
	}
	loc := time.FixedZone("CST", 8*3600)
	return time.Unix(ts, 0).In(loc).Format("2006-01-02 15:04:05")
}
func decode(data []byte) (map[string]any, error) {
	var m map[string]any
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	e := d.Decode(&m)
	return m, e
}
func form(values url.Values) string { return values.Encode() }
