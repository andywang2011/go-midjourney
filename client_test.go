package midjourney

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewClient_Validate(t *testing.T) {
	if _, err := NewClient(Config{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestImagine_Fetch_Normalize(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc(APIImagine, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-KEY") != "k" {
			t.Fatalf("missing api key")
		}
		_ = json.NewEncoder(w).Encode(TaskCreateResp{TaskID: "t1", Status: StatusSuccess})
	})
	mux.HandleFunc(APIFetch, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(FetchResp{
			TaskID: "t1",
			Status: StatusFinished,
			TaskResult: FetchTaskResult{
				ImageURL:     "https://cdn.example/a.png",
				ImageURLs:    []string{"https://cdn.example/1.png"},
				TaskProgress: 100,
				Actions:      []string{"upscale1"},
			},
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	c, err := NewClient(Config{Host: srv.URL, APIKey: "k", HTTPClient: srv.Client()})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	ctx := context.Background()
	created, err := c.Imagine(ctx, ImagineReq{Prompt: "cat", ProcessMode: "fast"})
	if err != nil {
		t.Fatal(err)
	}
	if created.TaskID != "t1" {
		t.Fatalf("task id=%s", created.TaskID)
	}

	fetched, err := c.Fetch(ctx, FetchReq{TaskID: "t1"})
	if err != nil {
		t.Fatal(err)
	}
	n := NormalizeFetch(fetched)
	if !TaskFinished(n.Status) || n.ImageURL == "" || len(n.AllowActions) != 1 {
		t.Fatalf("normalized=%+v", n)
	}
}

func TestCancel_Validation(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc(APICancel, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(CancelResp{Code: 0, Message: "ok"})
	})
	mux.HandleFunc(APIValidation, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(ValidationResp{Prompt: "p", AspectRatio: "1:1"})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	c, err := NewClientWithHTTPClient(Config{Host: srv.URL, APIKey: "k"}, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := c.Cancel(ctx, CancelReq{TaskIDs: []string{"t1"}}); err != nil {
		t.Fatal(err)
	}
	v, err := c.Validation(ctx, ValidationReq{Prompt: "p"})
	if err != nil || v.AspectRatio != "1:1" {
		t.Fatalf("validation=%+v err=%v", v, err)
	}
}

func TestParseFetchJSON(t *testing.T) {
	raw := []byte(`{"task_id":"x","status":"failed","task_result":{"error_messages":["boom"]}}`)
	resp, err := ParseFetchJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	n := NormalizeFetch(resp)
	if !TaskFailed(n.Status) || len(n.ErrorMessages) != 1 {
		t.Fatalf("%+v", n)
	}
}

func TestStatusHelpers(t *testing.T) {
	if !TaskInProgress(StatusPending) || TaskFinished(StatusPending) {
		t.Fatal("pending")
	}
	if TaskFinished(StatusSuccess) {
		t.Fatal("success means accepted, not finished")
	}
	if !TaskFinished(" Finished ") {
		t.Fatal("finished should match case-insensitively")
	}
}

func TestNon2xx_APIError(t *testing.T) {
	for _, tc := range []struct {
		code      int
		temporary bool
	}{{400, false}, {401, false}, {429, true}, {502, true}} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.code)
			_, _ = w.Write([]byte(`{"message":"nope"}`))
		}))
		c, err := NewClient(Config{Host: srv.URL, APIKey: "k", HTTPClient: srv.Client()})
		if err != nil {
			t.Fatal(err)
		}
		_, err = c.Fetch(context.Background(), FetchReq{TaskID: "t"})
		srv.Close()
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != tc.code || apiErr.Temporary() != tc.temporary {
			t.Fatalf("code %d: err=%v", tc.code, err)
		}
	}
}

func TestBodyLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(bytes.Repeat([]byte("a"), MaxResponseBytes+1))
	}))
	t.Cleanup(srv.Close)
	c, err := NewClient(Config{Host: srv.URL, APIKey: "k", HTTPClient: srv.Client()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Fetch(context.Background(), FetchReq{TaskID: "t"}); err == nil ||
		!strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("expected body limit error, got %v", err)
	}
}
