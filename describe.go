package midjourney

import "context"

// APIDescribe reverse-prompts an image.
const APIDescribe = "/mj/v2/describe"

// DescribeReq is the input for Describe.
type DescribeReq struct {
	ImageURL string `json:"image_url"`
	WebhookFields
}

// DescribeResp is the output for Describe.
type DescribeResp = TaskCreateResp

// Describe submits an image describe job.
func (c *client) Describe(ctx context.Context, req DescribeReq) (*DescribeResp, error) {
	return call[TaskCreateResp](ctx, c, APIDescribe, req)
}
