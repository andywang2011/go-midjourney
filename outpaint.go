package midjourney

import "context"

// APIOutpaint zooms out / outpaints an origin task.
const APIOutpaint = "/mj/v2/outpaint"

// OutpaintReq is the input for Outpaint.
type OutpaintReq struct {
	OriginTaskID string `json:"origin_task_id"`
	Prompt       string `json:"prompt"`
	ZoomRatio    string `json:"zoom_ratio"`
	AspectRatio  string `json:"aspect_ratio"`
	WebhookFields
}

// OutpaintResp is the output for Outpaint.
type OutpaintResp = TaskCreateResp

// Outpaint submits an outpaint job.
func (c *client) Outpaint(ctx context.Context, req OutpaintReq) (*OutpaintResp, error) {
	return call[TaskCreateResp](ctx, c, APIOutpaint, req)
}
