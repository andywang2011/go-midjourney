package midjourney

import "context"

// APIVariation creates a variation of a grid cell.
const APIVariation = "/mj/v2/variation"

// VariationReq is the input for Variation.
type VariationReq struct {
	OriginTaskID string `json:"origin_task_id"`
	Index        string `json:"index"`
	Prompt       string `json:"prompt"`
	AspectRatio  string `json:"aspect_ratio"`
	WebhookFields
}

// VariationResp is the output for Variation.
type VariationResp = TaskCreateResp

// Variation submits a variation job.
func (c *client) Variation(ctx context.Context, req VariationReq) (*VariationResp, error) {
	return call[TaskCreateResp](ctx, c, APIVariation, req)
}
