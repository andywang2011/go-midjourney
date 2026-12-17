package midjourney

import "context"

// APIValidation validates a prompt before submit.
const APIValidation = "/mj/v2/validation"

// ValidationReq is the input for Validation.
type ValidationReq struct {
	Prompt string `json:"prompt"`
}

// ValidationResp is the output for Validation.
type ValidationResp struct {
	// Prompt is the normalized prompt.
	Prompt string `json:"Prompt"`
	// ErrorMessage is non-empty when validation failed.
	ErrorMessage string `json:"ErrorMessage"`
	// AspectRatio is detected from the prompt when present.
	AspectRatio string `json:"AspectRatio"`
}

// Validation checks a prompt against upstream rules.
func (c *client) Validation(ctx context.Context, req ValidationReq) (*ValidationResp, error) {
	return call[ValidationResp](ctx, c, APIValidation, req)
}
