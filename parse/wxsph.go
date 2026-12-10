package parse

import "context"

// Wxsph resolves WeChat Channels share links through the cloud API.
type Wxsph struct{ baseParser }

func NewWxsph(o Options) *Wxsph { return &Wxsph{newBase(o)} }

func (w *Wxsph) Parse(ctx context.Context, input string) Response {
	link, _, _ := selectLink(input, Options{})
	if link == "" {
		return fail(400, "没有找到有效的视频号链接")
	}
	return w.parseCloud(ctx, link, "wxsph")
}
