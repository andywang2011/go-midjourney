package midjourney

import "context"

// APIInpaint runs regional inpainting.
const APIInpaint = "/mj/v2/inpaint"

// InpaintReq is the input for Inpaint.
type InpaintReq struct {
	OriginTaskID string `json:"origin_task_id"`
	Prompt       string `json:"prompt"`
	ProcessMode  string `json:"process_mode"`
	Mask         string `json:"mask"`
	WebhookFields
}

// InpaintResp is the output for Inpaint.
type InpaintResp = TaskCreateResp

// Inpaint submits an inpaint job.
func (c *client) Inpaint(ctx context.Context, req InpaintReq) (*InpaintResp, error) {
	return call[TaskCreateResp](ctx, c, APIInpaint, req)
}
