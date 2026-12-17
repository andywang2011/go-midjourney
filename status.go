package midjourney

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Upstream status values. StatusSuccess is what a create call returns when the
// job is accepted; it is not a task outcome. Fetch and webhook payloads use
// StatusPending, StatusProcessing, StatusFinished and StatusFailed.
const (
	StatusSuccess    = "success"
	StatusPending    = "pending"
	StatusProcessing = "processing"
	StatusFinished   = "finished"
	StatusFailed     = "failed"
)

// TaskFinished reports whether a fetch/webhook status is terminal success.
// It does not accept StatusSuccess, which only means a create call was accepted.
func TaskFinished(status string) bool {
	return strings.ToLower(strings.TrimSpace(status)) == StatusFinished
}

// TaskFailed reports whether a fetch/webhook status is terminal failure.
func TaskFailed(status string) bool {
	return strings.ToLower(strings.TrimSpace(status)) == StatusFailed
}

// TaskInProgress reports whether the remote task is still running.
func TaskInProgress(status string) bool {
	s := strings.ToLower(strings.TrimSpace(status))
	return s == StatusPending || s == StatusProcessing
}

// NormalizedResult is a provider-neutral view of a FetchResp / webhook body.
type NormalizedResult struct {
	// Status is the upstream task status.
	Status string
	// Progress is 0-100 when known.
	Progress int
	// ImageURL is the primary image URL.
	ImageURL string
	// ImageURLs are grid or split image URLs.
	ImageURLs []string
	// IntermediateImageURLs are progress frames.
	IntermediateImageURLs []string
	// DiscordImageURL is the Discord CDN URL when present.
	DiscordImageURL string
	// AllowActions lists Midjourney follow-up actions.
	AllowActions []string
	// Message is a human-readable status or describe text.
	Message string
	// ErrorMessages collects upstream error strings.
	ErrorMessages []string
	// Raw holds the original FetchResp when parsed from Fetch.
	Raw *FetchResp
}

// NormalizeFetch maps a FetchResp into NormalizedResult.
func NormalizeFetch(resp *FetchResp) NormalizedResult {
	if resp == nil {
		return NormalizedResult{}
	}
	out := NormalizedResult{
		Status:                resp.Status,
		Progress:              resp.TaskResult.TaskProgress,
		ImageURL:              firstNonEmpty(resp.TaskResult.ImageURL, resp.TaskResult.PermanentURL),
		ImageURLs:             append([]string(nil), resp.TaskResult.ImageURLs...),
		IntermediateImageURLs: append([]string(nil), resp.TaskResult.IntermediateImageURLs...),
		DiscordImageURL:       resp.TaskResult.DiscordImageURL,
		AllowActions:          append([]string(nil), resp.TaskResult.Actions...),
		Message:               resp.TaskResult.Message,
		Raw:                   resp,
	}
	for _, e := range resp.TaskResult.ErrorMessages {
		if e == nil {
			continue
		}
		out.ErrorMessages = append(out.ErrorMessages, stringifyErr(e))
	}
	return out
}

// ParseFetchJSON unmarshals a fetch or webhook JSON body into FetchResp.
func ParseFetchJSON(body []byte) (*FetchResp, error) {
	var resp FetchResp
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("midjourney: parse fetch json: %w", err)
	}
	return &resp, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func stringifyErr(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case fmt.Stringer:
		return t.String()
	default:
		b, err := json.Marshal(t)
		if err != nil {
			return fmt.Sprintf("%v", t)
		}
		return string(b)
	}
}
