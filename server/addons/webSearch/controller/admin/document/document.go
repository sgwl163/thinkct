package document

import (
	"context"

	apiDocument "hotgo/addons/webSearch/api/admin/document"
	"hotgo/addons/webSearch/model/input/sysin"
	"hotgo/addons/webSearch/service"
)

var Document = cDocument{}

type cDocument struct{}

func (c *cDocument) List(ctx context.Context, req *apiDocument.ListReq) (*apiDocument.ListRes, error) {
	list, total, err := service.SysSearch().Documents(ctx, &req.DocumentListInp)
	if err != nil {
		return nil, err
	}
	if list == nil {
		list = []*sysin.DocumentListModel{}
	}
	res := &apiDocument.ListRes{List: list}
	res.PageRes.Pack(&req.PageReq, total)
	return res, nil
}

func (c *cDocument) View(ctx context.Context, req *apiDocument.ViewReq) (*apiDocument.ViewRes, error) {
	model, err := service.SysSearch().DocumentView(ctx, &req.DocumentIDInp)
	if err != nil {
		return nil, err
	}
	return &apiDocument.ViewRes{DocumentDetailModel: model}, nil
}

func (c *cDocument) Edit(ctx context.Context, req *apiDocument.EditReq) (*apiDocument.EditRes, error) {
	return &apiDocument.EditRes{}, service.SysSearch().DocumentEdit(ctx, &req.DocumentEditInp)
}

func (c *cDocument) Delete(ctx context.Context, req *apiDocument.DeleteReq) (*apiDocument.DeleteRes, error) {
	return &apiDocument.DeleteRes{}, service.SysSearch().DocumentDelete(ctx, &req.DocumentIDInp)
}

func (c *cDocument) Status(ctx context.Context, req *apiDocument.StatusReq) (*apiDocument.StatusRes, error) {
	return &apiDocument.StatusRes{}, service.SysSearch().DocumentStatus(ctx, &req.DocumentStatusInp)
}
