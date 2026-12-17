package midjourney_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	midjourney "github.com/andywang2011/go-midjourney"
)

func ExampleClient_Imagine() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"task_id":"demo-task","status":"success","message":"ok"}`)
	}))
	defer srv.Close()

	client, err := midjourney.NewClient(midjourney.Config{
		Host:       srv.URL,
		APIKey:     "demo-key",
		HTTPClient: srv.Client(),
	})
	if err != nil {
		panic(err)
	}
	defer client.Close()

	resp, err := client.Imagine(context.Background(), midjourney.ImagineReq{
		Prompt:      "a red bicycle --v 6",
		ProcessMode: "fast",
		AspectRatio: "1:1",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(resp.TaskID, resp.Status)
	// Output: demo-task success
}
