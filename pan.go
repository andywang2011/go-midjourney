package midjourney

import "context"

// APIPan pans in a direction from an origin task.
const APIPan = "/mj/v2/pan"

// PanReq is the input for Pan.
type PanReq struct {
	OriginTaskID string `json:"origin_task_id"`
	Prompt       string `json:"prompt"`
	Direction    string `json:"direction"`
	WebhookFields
}

// PanResp is the output for Pan.
type PanResp = TaskCreateResp

// Pan submits a pan job.
func (c *client) Pan(ctx context.Context, req PanReq) (*PanResp, error) {
	return call[TaskCreateResp](ctx, c, APIPan, req)
}
