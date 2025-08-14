package shipping

import (
	"context"
	"github.com/ArtisanCloud/PowerWeChat/v3/src/kernel"
	"github.com/ArtisanCloud/PowerWeChat/v3/src/kernel/power"
	"github.com/ArtisanCloud/PowerWeChat/v3/src/kernel/response"
)

type Client struct {
	BaseClient *kernel.BaseClient
}

// 上传发货信息（普通订单）
// 参考：wxa 发货信息管理服务
func (comp *Client) UploadShippingInfo(ctx context.Context, options *power.HashMap) (*response.ResponseMiniProgram, error) {
	result := &response.ResponseMiniProgram{}
	_, err := comp.BaseClient.HttpPostJson(ctx, "wxa/sec/order/upload_shipping_info", options, nil, nil, result)
	return result, err
}

// 上传发货信息（合单订单）
// 参考：wxa 发货信息管理服务
func (comp *Client) UploadCombinedShippingInfo(ctx context.Context, options *power.HashMap) (*response.ResponseMiniProgram, error) {
	result := &response.ResponseMiniProgram{}
	_, err := comp.BaseClient.HttpPostJson(ctx, "wxa/sec/order/upload_combined_shipping_info", options, nil, nil, result)
	return result, err
}