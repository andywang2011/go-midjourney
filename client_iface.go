package midjourney

import "context"

// Client is the Midjourney (GoAPI) API surface returned by NewClient.
type Client interface {
	Imagine(ctx context.Context, req ImagineReq) (*ImagineResp, error)
	Blend(ctx context.Context, req BlendReq) (*BlendResp, error)
	Describe(ctx context.Context, req DescribeReq) (*DescribeResp, error)
	Upscale(ctx context.Context, req UpscaleReq) (*UpscaleResp, error)
	Variation(ctx context.Context, req VariationReq) (*VariationResp, error)
	Reroll(ctx context.Context, req RerollReq) (*RerollResp, error)
	Inpaint(ctx context.Context, req InpaintReq) (*InpaintResp, error)
	Outpaint(ctx context.Context, req OutpaintReq) (*OutpaintResp, error)
	Pan(ctx context.Context, req PanReq) (*PanResp, error)
	Cancel(ctx context.Context, req CancelReq) (*CancelResp, error)
	Validation(ctx context.Context, req ValidationReq) (*ValidationResp, error)
	Fetch(ctx context.Context, req FetchReq) (*FetchResp, error)
	Close() error
}
