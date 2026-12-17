package midjourney

import "context"

// APIBlend blends multiple images.
const APIBlend = "/mj/v2/blend"

// BlendReq is the input for Blend.
type BlendReq struct {
	ImageURLs   []string `json:"image_urls"`
	ProcessMode string   `json:"process_mode"`
	Dimension   string   `json:"dimension"`
	WebhookFields
}

// BlendResp is the output for Blend.
type BlendResp = TaskCreateResp

// Blend submits an image blend job.
func (c *client) Blend(ctx context.Context, req BlendReq) (*BlendResp, error) {
	return call[TaskCreateResp](ctx, c, APIBlend, req)
}
