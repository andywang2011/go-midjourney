package midjourney

// TaskCreateResp is the common create-task envelope returned by most /mj/v2 APIs.
type TaskCreateResp struct {
	// TaskID is the upstream Midjourney task id.
	TaskID string `json:"task_id"`
	// Status is typically "success" on accepted create calls.
	Status string `json:"status"`
	// Message is an upstream human-readable message.
	Message string `json:"message"`
}

// WebhookFields are optional callback knobs shared by create APIs.
type WebhookFields struct {
	// WebhookEndpoint receives progress and completion callbacks.
	WebhookEndpoint string `json:"webhook_endpoint,omitempty"`
	// WebhookSecret is echoed back by GoAPI in the X-Webhook-Secret header of
	// each delivery; the receiver compares it in constant time.
	WebhookSecret string `json:"webhook_secret,omitempty"`
	// NotifyProgress asks the upstream to emit progress webhooks.
	NotifyProgress bool `json:"notify_progress,omitempty"`
}
