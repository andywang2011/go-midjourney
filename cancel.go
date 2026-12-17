package midjourney

import "context"

// APICancel cancels upstream tasks.
const APICancel = "/mj/v2/cancel"

// CancelReq is the input for Cancel.
type CancelReq struct {
	TaskIDs []string `json:"task_ids"`
}

// CancelResp is the output for Cancel.
type CancelResp struct {
	// Code is the upstream result code.
	Code int `json:"code"`
	// Message is the upstream message.
	Message string `json:"message"`
}

// Cancel cancels one or more Midjourney tasks.
func (c *client) Cancel(ctx context.Context, req CancelReq) (*CancelResp, error) {
	return call[CancelResp](ctx, c, APICancel, req)
}
