package sys

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/consts"
	"hotgo/addons/webSearch/model/input/sysin"
)

const documentListFields = "d.id,d.site_id,d.url,d.title,d.snippet,d.language,d.published_at,d.fetched_at,d.status"

func (s *sSysSearch) Documents(ctx context.Context, in *sysin.DocumentListInp) ([]*sysin.DocumentListModel, int, error) {
	if in == nil {
		return nil, 0, gerror.New("收录内容列表参数不能为空")
	}
	if err := in.Filter(ctx); err != nil {
		return nil, 0, err
	}
	var total int
	mod := g.DB().Model(documentTable).As("d").Ctx(ctx)
	if in.SiteID > 0 {
		mod = mod.Where("d.site_id", in.SiteID)
	}
	if in.Status > 0 {
		mod = mod.Where("d.status", in.Status)
	}
	if in.Keyword != "" {
		like := "%" + in.Keyword + "%"
		mod = mod.Where("(d.title LIKE ? OR d.url LIKE ?)", like, like)
	}
	var rows []*sysin.DocumentListModel
	err := mod.Fields(documentListFields).OrderDesc("d.fetched_at").OrderDesc("d.id").
		Page(in.Page, in.PerPage).ScanAndCount(&rows, &total, false)
	if err != nil {
		return nil, 0, gerror.Wrap(err, "读取已收录内容失败")
	}
	return rows, total, nil
}

func (s *sSysSearch) DocumentView(ctx context.Context, in *sysin.DocumentIDInp) (*sysin.DocumentDetailModel, error) {
	if in == nil {
		return nil, gerror.New("收录内容详情参数不能为空")
	}
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}
	var row *sysin.DocumentDetailModel
	err := g.DB().Model(documentTable).As("d").Ctx(ctx).
		LeftJoin(documentContentTable+" c", "c.document_id=d.id").Where("d.id", in.ID).
		Fields(documentListFields + ",COALESCE(c.content, '') AS content").Scan(&row)
	if err != nil && !isNoRows(err) {
		return nil, gerror.Wrap(err, "读取已收录内容详情失败")
	}
	if row == nil {
		return nil, gerror.New("已收录内容不存在")
	}
	return row, nil
}

func (s *sSysSearch) DocumentEdit(ctx context.Context, in *sysin.DocumentEditInp) error {
	if in == nil {
		return gerror.New("收录内容参数不能为空")
	}
	if err := in.Filter(ctx); err != nil {
		return err
	}

	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		documents := tx.Model(documentTable).Ctx(ctx).Safe()
		normalizedURL := in.URL
		checkScope := in.ID == 0
		if in.ID > 0 {
			row, err := documents.Where("id", in.ID).Fields("site_id,url,status").LockUpdate().One()
			if err != nil {
				return gerror.Wrap(err, "读取待编辑文档失败")
			}
			if row.IsEmpty() {
				return gerror.New("已收录内容不存在")
			}
			if row["status"].Int() == consts.DocumentPendingDeletion {
				return gerror.New("待删除的文档不能编辑")
			}
			checkScope = row["site_id"].Int64() != in.SiteID || row["url"].String() != in.URL
		}
		if checkScope {
			var err error
			normalizedURL, err = resolveDocumentURL(tx.Model(siteTable).Ctx(ctx), in.SiteID, in.URL)
			if err != nil {
				return err
			}
		}

		data := g.Map{
			"title": in.Title, "snippet": in.Snippet, "language": in.Language,
			"published_at": in.PublishedAt,
			"content_hash": fmt.Sprintf("%x", sha256.Sum256([]byte(in.Content))),
		}
		if checkScope {
			urlHash := sha256.Sum256([]byte(normalizedURL))
			data["site_id"], data["url"], data["url_hash"] = in.SiteID, normalizedURL, urlHash[:]
		}
		documentID := in.ID
		var err error
		if documentID == 0 {
			data["fetched_at"], data["status"] = time.Now(), in.Status
			documentID, err = documents.Data(data).InsertAndGetId()
		} else {
			_, err = documents.Where("id", documentID).Data(data).Update()
		}
		if err != nil {
			if isDuplicateDocumentError(err) {
				return gerror.New("该站点下已存在相同 URL 的文档")
			}
			return gerror.Wrap(err, "保存已收录内容失败")
		}
		// 手工编辑不管理图片，保留已有图片元数据。
		if _, err = tx.Model(documentContentTable).Ctx(ctx).Data(g.Map{
			"document_id": documentID, "content": in.Content,
		}).OnConflict("(document_id)").Save(); err != nil {
			return gerror.Wrap(err, "保存文档正文失败")
		}
		return nil
	})
}

func (s *sSysSearch) DocumentDelete(ctx context.Context, in *sysin.DocumentIDInp) error {
	if in == nil {
		return gerror.New("删除收录内容参数不能为空")
	}
	if err := in.Filter(ctx); err != nil {
		return err
	}
	if err := deleteDocumentByID(ctx, in.ID); err != nil {
		return gerror.Wrap(err, "删除已收录内容失败")
	}
	return nil
}

func (s *sSysSearch) DocumentStatus(ctx context.Context, in *sysin.DocumentStatusInp) error {
	if in == nil {
		return gerror.New("收录内容状态参数不能为空")
	}
	if err := in.Filter(ctx); err != nil {
		return err
	}
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		document := tx.Model(documentTable).Ctx(ctx).Where("id", in.ID).Safe()
		row, err := document.Fields("site_id,url,status").LockUpdate().One()
		if err != nil {
			return gerror.Wrap(err, "读取待变更文档失败")
		}
		if row.IsEmpty() {
			return gerror.New("已收录内容不存在")
		}
		status := row["status"].Int()
		if status == consts.DocumentPendingDeletion {
			return gerror.New("待删除的文档不能变更状态")
		}
		if status == in.Status {
			return nil
		}
		if in.Status == consts.DocumentIndexed {
			if _, err = resolveDocumentURL(tx.Model(siteTable).Ctx(ctx), row["site_id"].Int64(), row["url"].String()); err != nil {
				return err
			}
		}
		if _, err = document.Data(g.Map{"status": in.Status}).Update(); err != nil {
			return gerror.Wrap(err, "更新已收录内容状态失败")
		}
		return nil
	})
}

func resolveDocumentURL(sites *gdb.Model, siteID int64, rawURL string) (string, error) {
	var site *siteConfig
	if err := sites.Where("id", siteID).Where("status", 1).WhereNull("deleted_at").Scan(&site); err != nil && !isNoRows(err) {
		return "", gerror.Wrap(err, "读取文档所属站点失败")
	}
	if site == nil {
		return "", gerror.New("搜索站点不存在或已停用")
	}
	client, _, err := site.clientAndSeed()
	if err != nil {
		return "", gerror.Wrap(err, "站点抓取配置无效")
	}
	url, err := client.ResolvePage(rawURL, "")
	if err != nil {
		return "", gerror.New("文档 URL 不符合站点当前抓取范围")
	}
	return url, nil
}

func isDuplicateDocumentError(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}
