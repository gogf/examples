// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT. 
// =================================================================================

package sdk

import (
	"context"

	"github.com/gogf/gf/contrib/sdk/httpclient/v2"
	"github.com/gogf/gf/v2/text/gstr"

	"httpserver/sdk-httpclient/api/user"
	"httpserver/sdk-httpclient/api/user/v1"
)

type implementerUserV1 struct {
	*httpclient.Client
}

func (i *implementer) UserV1() user.IUserV1 {
	var (
		client = httpclient.New(i.config)
		prefix = gstr.TrimRight(i.config.URL, "/") + ""
	)
	client.Client = client.Prefix(prefix)
	return &implementerUserV1{client}
}

func (i *implementerUserV1) Create(ctx context.Context, req *v1.CreateReq) (res *v1.CreateRes, err error) {
	err = i.Request(ctx, req, &res)
	return
}

func (i *implementerUserV1) GetOne(ctx context.Context, req *v1.GetOneReq) (res *v1.GetOneRes, err error) {
	err = i.Request(ctx, req, &res)
	return
}

func (i *implementerUserV1) GetList(ctx context.Context, req *v1.GetListReq) (res *v1.GetListRes, err error) {
	err = i.Request(ctx, req, &res)
	return
}

func (i *implementerUserV1) Update(ctx context.Context, req *v1.UpdateReq) (res *v1.UpdateRes, err error) {
	err = i.Request(ctx, req, &res)
	return
}

func (i *implementerUserV1) Delete(ctx context.Context, req *v1.DeleteReq) (res *v1.DeleteRes, err error) {
	err = i.Request(ctx, req, &res)
	return
}

