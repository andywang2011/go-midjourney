package midjourney

import (
	"context"
	"errors"
	"testing"
)

// mockClient is a test double for Client.
type mockClient struct {
	imagine func(context.Context, ImagineReq) (*ImagineResp, error)
	fetch   func(context.Context, FetchReq) (*FetchResp, error)
}

func (m *mockClient) Imagine(ctx context.Context, req ImagineReq) (*ImagineResp, error) {
	if m.imagine != nil {
		return m.imagine(ctx, req)
	}
	return nil, errors.New("not implemented")
}
func (m *mockClient) Blend(context.Context, BlendReq) (*BlendResp, error) {
	return nil, errors.New("not implemented")
}
func (m *mockClient) Describe(context.Context, DescribeReq) (*DescribeResp, error) {
	return nil, errors.New("not implemented")
}
func (m *mockClient) Upscale(context.Context, UpscaleReq) (*UpscaleResp, error) {
	return nil, errors.New("not implemented")
}
func (m *mockClient) Variation(context.Context, VariationReq) (*VariationResp, error) {
	return nil, errors.New("not implemented")
}
func (m *mockClient) Reroll(context.Context, RerollReq) (*RerollResp, error) {
	return nil, errors.New("not implemented")
}
func (m *mockClient) Inpaint(context.Context, InpaintReq) (*InpaintResp, error) {
	return nil, errors.New("not implemented")
}
func (m *mockClient) Outpaint(context.Context, OutpaintReq) (*OutpaintResp, error) {
	return nil, errors.New("not implemented")
}
func (m *mockClient) Pan(context.Context, PanReq) (*PanResp, error) {
	return nil, errors.New("not implemented")
}
func (m *mockClient) Cancel(context.Context, CancelReq) (*CancelResp, error) {
	return nil, errors.New("not implemented")
}
func (m *mockClient) Validation(context.Context, ValidationReq) (*ValidationResp, error) {
	return nil, errors.New("not implemented")
}
func (m *mockClient) Fetch(ctx context.Context, req FetchReq) (*FetchResp, error) {
	if m.fetch != nil {
		return m.fetch(ctx, req)
	}
	return nil, errors.New("not implemented")
}
func (m *mockClient) Close() error { return nil }

func TestMockClient_Imagine(t *testing.T) {
	m := &mockClient{imagine: func(context.Context, ImagineReq) (*ImagineResp, error) {
		return &ImagineResp{TaskID: "m1", Status: StatusSuccess}, nil
	}}
	resp, err := m.Imagine(context.Background(), ImagineReq{Prompt: "x"})
	if err != nil || resp.TaskID != "m1" {
		t.Fatalf("%v %+v", err, resp)
	}
}
