package midjourney

import "context"

// APIUpscale upscales one grid cell.
const APIUpscale = "/mj/v2/upscale"

// UpscaleReq is the input for Upscale.
type UpscaleReq struct {
	OriginTaskID string `json:"origin_task_id"`
	Index        string `json:"index"`
	WebhookFields
}

// UpscaleResp is the output for Upscale.
type UpscaleResp = TaskCreateResp

// Upscale submits an upscale job.
func (c *client) Upscale(ctx context.Context, req UpscaleReq) (*UpscaleResp, error) {
	return call[TaskCreateResp](ctx, c, APIUpscale, req)
}
