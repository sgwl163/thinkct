package extension

import (
	"context"

	"hotgo/addons/webSearch/api/admin/extension"
	"hotgo/addons/webSearch/model/input/sysin"
	"hotgo/addons/webSearch/service"
)

type cExtension struct{}

var Extension = new(cExtension)

func (*cExtension) List(ctx context.Context, req *extension.ListReq) (*extension.ListRes, error) {
	list, total, err := service.SysExtension().List(ctx, &req.ExtensionListInp)
	if err != nil {
		return nil, err
	}
	if list == nil {
		list = []*sysin.ExtensionListModel{}
	}
	res := &extension.ListRes{List: list}
	res.PageRes.Pack(&req.PageReq, total)
	return res, nil
}

func (*cExtension) View(ctx context.Context, req *extension.ViewReq) (*extension.ViewRes, error) {
	rule, err := service.SysExtension().View(ctx, &req.ExtensionViewInp)
	if err != nil {
		return nil, err
	}
	return &extension.ViewRes{ExtensionModel: rule}, nil
}

func (*cExtension) Edit(ctx context.Context, req *extension.EditReq) (*extension.EditRes, error) {
	return &extension.EditRes{}, service.SysExtension().Edit(ctx, &req.ExtensionEditInp)
}

func (*cExtension) Delete(ctx context.Context, req *extension.DeleteReq) (*extension.DeleteRes, error) {
	return &extension.DeleteRes{}, service.SysExtension().Delete(ctx, &req.ExtensionDeleteInp)
}

func (*cExtension) Status(ctx context.Context, req *extension.StatusReq) (*extension.StatusRes, error) {
	return &extension.StatusRes{}, service.SysExtension().Status(ctx, &req.ExtensionStatusInp)
}

func (*cExtension) Preview(ctx context.Context, req *extension.PreviewReq) (*extension.PreviewRes, error) {
	result, err := service.SysExtension().Preview(ctx, &req.ExtensionPreviewInp)
	if err != nil {
		return nil, err
	}
	return &extension.PreviewRes{ExtensionPreviewModel: result}, nil
}
