package midjourney

import "context"

// APIImagine is the text-to-image endpoint.
// Doc: https://docs.goapi.ai/ (GoAPI Midjourney imagine)
const APIImagine = "/mj/v2/imagine"

// ImagineReq is the input for Imagine.
type ImagineReq struct {
	Prompt      string `json:"prompt"`
	ProcessMode string `json:"process_mode"`
	AspectRatio string `json:"aspect_ratio"`
	WebhookFields
}

// ImagineResp is the output for Imagine.
type ImagineResp = TaskCreateResp

// Imagine submits a text-to-image job.
func (c *client) Imagine(ctx context.Context, req ImagineReq) (*ImagineResp, error) {
	return call[TaskCreateResp](ctx, c, APIImagine, req)
}
