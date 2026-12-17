package midjourney

import "context"

// APIReroll re-rolls an origin task.
const APIReroll = "/mj/v2/reroll"

// RerollReq is the input for Reroll.
type RerollReq struct {
	OriginTaskID string `json:"origin_task_id"`
	Prompt       string `json:"prompt"`
	WebhookFields
}

// RerollResp is the output for Reroll.
type RerollResp = TaskCreateResp

// Reroll submits a reroll job.
func (c *client) Reroll(ctx context.Context, req RerollReq) (*RerollResp, error) {
	return call[TaskCreateResp](ctx, c, APIReroll, req)
}
