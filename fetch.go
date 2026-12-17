package midjourney

import "context"

// APIFetch polls task status and results.
const APIFetch = "/mj/v2/fetch"

// FetchReq is the input for Fetch.
type FetchReq struct {
	TaskID string `json:"task_id"`
}

// FetchResp is the output for Fetch (and webhook payloads of the same shape).
type FetchResp struct {
	TaskID      string `json:"task_id"`
	Status      string `json:"status"`
	ProcessTime int    `json:"process_time"`
	RetryCount  int    `json:"retry_count"`
	Meta        struct {
		AccountID     string           `json:"account_id"`
		TaskType      string           `json:"task_type"`
		OriginTaskID  string           `json:"origin_task_id"`
		BotHash       string           `json:"bot_hash"`
		BotID         int              `json:"bot_id"`
		TransactionID int              `json:"transaction_id"`
		ModelVersion  string           `json:"model_version"`
		ProcessMode   string           `json:"process_mode"`
		QuotaFrozen   int              `json:"quota_frozen"`
		FrozenCredit  int              `json:"frozen_credit"`
		CreatedAt     int              `json:"created_at"`
		CreatedAtUTC  string           `json:"created_at_utc"`
		StartedAt     int              `json:"started_at"`
		StartedAtUTC  string           `json:"started_at_utc"`
		EndedAt       int              `json:"ended_at"`
		EndedAtUTC    string           `json:"ended_at_utc"`
		TaskRequest   FetchTaskRequest `json:"task_request"`
		TaskParam     FetchTaskParam   `json:"task_param"`
	} `json:"meta"`
	TaskResult FetchTaskResult `json:"task_result"`
}

// FetchTaskRequest is meta.task_request.
type FetchTaskRequest struct {
	AspectRatio       string `json:"aspect_ratio"`
	AutoUpload        bool   `json:"auto_upload"`
	BotID             int    `json:"bot_id"`
	NotifyProgress    bool   `json:"notify_progress"`
	ProcessMode       string `json:"process_mode"`
	Prompt            string `json:"prompt"`
	SkipPromptCheck   bool   `json:"skip_prompt_check"`
	SkipRetry         bool   `json:"skip_retry"`
	UploadPromptImage bool   `json:"upload_prompt_image"`
}

// FetchTaskParam is meta.task_param.
type FetchTaskParam struct {
	Prompt      string `json:"prompt"`
	Index       string `json:"index"`
	ZoomRatio   string `json:"zoom_ratio"`
	AspectRatio string `json:"aspect_ratio"`
	Direction   string `json:"direction"`
}

// FetchTaskResult is task_result.
type FetchTaskResult struct {
	DiscordImageURL       string   `json:"discord_image_url"`
	ImageURL              string   `json:"image_url"`
	ImageURLs             []string `json:"image_urls"`
	PermanentURL          string   `json:"permanent_url"`
	TaskProgress          int      `json:"task_progress"`
	IntermediateImageURLs []string `json:"intermediate_image_urls"`
	TemporaryImageURLs    []string `json:"temporary_image_urls"`
	ImageID               string   `json:"image_id"`
	Seed                  string   `json:"seed"`
	ResultMessageID       string   `json:"result_message_id"`
	QuotaUsed             int      `json:"quota_used"`
	Credit                int      `json:"credit"`
	Message               string   `json:"message"`
	Warning               string   `json:"warning"`
	ErrorMessages         []any    `json:"error_messages"`
	NeedRetry             bool     `json:"need_retry"`
	Actions               []string `json:"actions"`
}

// Fetch polls a Midjourney task by id.
func (c *client) Fetch(ctx context.Context, req FetchReq) (*FetchResp, error) {
	return call[FetchResp](ctx, c, APIFetch, req)
}
