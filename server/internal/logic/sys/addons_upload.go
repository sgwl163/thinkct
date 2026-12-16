package sys

import (
	"context"
	"errors"
	"io"

	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/contexts"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

const addonZipLimit = 160 << 20

// 限制并发校验的内存开销，校验完成后不保留上传内容。
var addonUploadSlot = make(chan struct{}, 1)

func (s *sSysAddons) UploadZip(ctx context.Context, src io.ReaderAt, size int64) (*sysin.AddonsUploadModel, error) {
	if contexts.GetUserId(ctx) <= 0 {
		return nil, errors.New("请先登录后台")
	}
	if src == nil || size <= 0 || size > addonZipLimit {
		return nil, errors.New("请选择不超过 160 MiB 的插件源码 ZIP")
	}
	select {
	case addonUploadSlot <- struct{}{}:
		defer func() { <-addonUploadSlot }()
	default:
		return nil, errors.New("正在校验另一个插件源码 ZIP，请稍后再试")
	}
	// 直接读取上传文件的 ZIP 目录和清单，避免复制整个压缩包。
	archive, err := addons.OpenSource(src, size)
	if err != nil {
		return nil, err
	}
	if contexts.GetModule(ctx) != consts.AppAdmin || !service.AdminRole().Verify(ctx, "/addons/build", "POST") {
		return nil, errors.New("导入插件源码需要创建插件权限")
	}
	lock, err := lockGenerationRecord(0)
	if err != nil {
		return nil, err
	}
	defer lock.Close()
	if err = archive.Import(); err != nil {
		return nil, err
	}
	return &sysin.AddonsUploadModel{Name: archive.Name, Version: archive.Version, PendingBuild: true}, nil
}
