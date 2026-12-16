package official

import (
	"context"
	"hotgo/addons/webSearch/api/admin/official"
	"hotgo/addons/webSearch/service"
)

type controller struct{}

var Official = new(controller)

func (*controller) OfficialList(ctx context.Context, req *official.ListReq) (*official.Response, error) {
	data, err := service.SysOfficial().Admin(ctx, "list", &req.OfficialInput)
	return &official.Response{Data: data}, err
}
func (*controller) OfficialView(ctx context.Context, req *official.ViewReq) (*official.Response, error) {
	data, err := service.SysOfficial().Admin(ctx, "view", &req.OfficialInput)
	return &official.Response{Data: data}, err
}
func (*controller) OfficialSubmit(ctx context.Context, req *official.SubmitReq) (*official.Response, error) {
	data, err := service.SysOfficial().Admin(ctx, "submit", &req.OfficialInput)
	return &official.Response{Data: data}, err
}
func (*controller) OfficialApprove(ctx context.Context, req *official.ApproveReq) (*official.Response, error) {
	data, err := service.SysOfficial().Admin(ctx, "approve", &req.OfficialInput)
	return &official.Response{Data: data}, err
}
func (*controller) OfficialReject(ctx context.Context, req *official.RejectReq) (*official.Response, error) {
	data, err := service.SysOfficial().Admin(ctx, "reject", &req.OfficialInput)
	return &official.Response{Data: data}, err
}
func (*controller) OfficialRevoke(ctx context.Context, req *official.RevokeReq) (*official.Response, error) {
	data, err := service.SysOfficial().Admin(ctx, "revoke", &req.OfficialInput)
	return &official.Response{Data: data}, err
}
func (*controller) OfficialRenew(ctx context.Context, req *official.RenewReq) (*official.Response, error) {
	data, err := service.SysOfficial().Admin(ctx, "renew", &req.OfficialInput)
	return &official.Response{Data: data}, err
}
