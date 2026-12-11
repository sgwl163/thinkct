package sys

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gofrs/flock"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/text/gstr"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/hggen"
	"hotgo/internal/library/hggen/views"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
	dbutil "hotgo/utility/db"
)

// generationLock 使用项目独立的进程锁，防止并发生成及热重载后的进程同时写共享目录。
func generationLock(id int64) *flock.Flock {
	root := gfile.Pwd()
	key := sha256.Sum256([]byte(root))
	return flock.New(filepath.Join(os.TempDir(), fmt.Sprintf("hotgo-generate-%x-%d.lock", key[:12], id)))
}

func lockGenerationRecord(id int64) (*flock.Flock, error) {
	lock := generationLock(id)
	locked, err := lock.TryLock()
	if err != nil {
		return nil, gerror.Wrap(err, "获取生成配置锁失败")
	}
	if !locked {
		return nil, gerror.New("生成配置正在使用，请稍后重试")
	}
	return lock, nil
}

// runBuildStage 记录关键阶段和耗时；不记录生成内容、SQL 或数据库配置。
func runBuildStage(ctx context.Context, id int64, stage string, execute func(context.Context) error) error {
	started := time.Now()
	g.Log().Info(ctx, "代码生成阶段开始", g.Map{"id": id, "stage": stage})
	succeeded := false
	defer func() {
		g.Log().Info(ctx, "代码生成阶段结束", g.Map{
			"id": id, "stage": stage, "elapsedMs": time.Since(started).Milliseconds(), "succeeded": succeeded,
		})
	}()
	err := execute(ctx)
	succeeded = err == nil
	return err
}

// Build 提交生成。
func (s *sSysGenCodes) Build(ctx context.Context, in *sysin.GenCodesBuildInp) (err error) {
	lock := generationLock(0)
	locked, err := lock.TryLock()
	if err != nil {
		return gerror.Wrap(err, "获取代码生成锁失败")
	}
	if !locked {
		return gerror.New("已有代码生成任务正在执行，请稍后重试")
	}
	defer lock.Close()

	// 已有记录从保存配置到写入最终状态始终持锁。新增记录在插入后才能按 ID 加锁。
	existing := in.Id > 0
	if existing {
		recordLock, err := lockGenerationRecord(in.Id)
		if err != nil {
			return err
		}
		defer recordLock.Close()
	}
	config, template, err := loadGenerationTemplate(ctx, &in.SysGenCodes)
	if err != nil {
		return err
	}
	saved, err := s.saveGenConfig(ctx, &sysin.GenCodesEditInp{SysGenCodes: in.SysGenCodes}, template)
	if err != nil {
		return err
	}
	in.SysGenCodes = saved.SysGenCodes
	if !existing {
		recordLock, err := lockGenerationRecord(in.Id)
		if err != nil {
			return err
		}
		defer recordLock.Close()
	}

	// 客户端超时或离开页面不能取消最后的生成结果更新。
	buildCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Minute)
	defer cancel()
	if err = runBuildStage(buildCtx, in.Id, "保存生成中状态", func(ctx context.Context) error {
		return s.setBuildStatus(ctx, &sysin.GenCodesStatusInp{Id: in.Id, Status: consts.GenCodesStatusRunning})
	}); err != nil {
		return gerror.Wrap(err, "保存生成中状态失败")
	}
	var buildErr error
	if panicErr := g.Try(buildCtx, func(ctx context.Context) {
		buildErr = runBuildStage(ctx, in.Id, "执行代码生成", func(ctx context.Context) error {
			return s.executeBuild(ctx, in, config, template)
		})
	}); panicErr != nil {
		buildErr = panicErr
	}
	err = buildErr
	status := consts.GenCodesStatusOk
	if err != nil {
		status = consts.GenCodesStatusFail
	}
	statusCtx, statusCancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer statusCancel()
	if statusErr := runBuildStage(statusCtx, in.Id, "保存生成结果", func(ctx context.Context) error {
		return s.setBuildStatus(ctx, &sysin.GenCodesStatusInp{Id: in.Id, Status: status})
	}); statusErr != nil {
		if err != nil {
			return gerror.Newf("生成未完成，且结果状态保存失败，请刷新核对：%s；%s", gerror.Current(err), gerror.Current(statusErr))
		}
		return gerror.Wrap(statusErr, "代码已生成，但结果状态保存失败，请刷新核对")
	}
	if err != nil {
		g.Log().Warningf(statusCtx, "生成代码失败 id:%d", in.Id)
		return gerror.Newf("生成未完成，可能已写入部分文件：%s", gerror.Current(err))
	}
	return nil
}

// executeBuild 各数据库共用文件发布流程，菜单按配置 ID 在事务内导入。
func (s *sSysGenCodes) executeBuild(ctx context.Context, in *sysin.GenCodesBuildInp, config *model.GenerateConfig, template *model.GenerateAppCrudTemplate) error {
	if template == nil {
		return hggen.Build(ctx, in)
	}
	manifest, err := loadBuildArtifacts(in.Id)
	if err != nil {
		return err
	}
	var preview *sysin.GenCodesPreviewModel
	if err = runBuildStage(ctx, in.Id, "生成预览", func(ctx context.Context) error {
		var previewErr error
		preview, previewErr = views.Curd.DoPreview(ctx, &views.CurdPreviewInput{
			In:        &sysin.GenCodesPreviewInp{SysGenCodes: in.SysGenCodes},
			DaoConfig: hggen.GetDaoConfig(in.DbName), Config: config,
		})
		return previewErr
	}); err != nil {
		return err
	}
	autoOps := in.Options.Get("autoOps").Strings()
	before := func(ctx context.Context) error {
		if gstr.InArray(autoOps, "runDao") {
			return runBuildStage(ctx, in.Id, "生成 DAO", hggen.Dao)
		}
		return nil
	}
	after := func(ctx context.Context) error {
		if gstr.InArray(autoOps, "runService") {
			return runBuildStage(ctx, in.Id, "生成服务接口", func(ctx context.Context) error {
				return s.generateBuildServices(ctx, &in.SysGenCodes, *template, false, manifest)
			})
		}
		return nil
	}
	scope := ""
	if template.IsAddon {
		scope = in.AddonName
	}
	return s.publishBuildPreview(ctx, manifest, preview, scope, before, after)
}

// publishBuildPreview 保持 DAO、代码、service、菜单的先后顺序，并逐文件持久化发布清单。
func (s *sSysGenCodes) publishBuildPreview(ctx context.Context, manifest *buildArtifactManifest, preview *sysin.GenCodesPreviewModel, logicScope string, before, after func(context.Context) error) error {
	if !validLogicScope(logicScope) {
		return gerror.New("插件服务范围不合法")
	}
	id := manifest.ID
	var err error
	for _, file := range preview.Views {
		if file != nil && file.Meth != consts.GenCodesBuildIgnore {
			if _, err = artifactKey(file.Path); err != nil {
				return err
			}
		}
	}
	if !manifest.present {
		if err = manifest.save(); err != nil {
			return err
		}
	}
	if err = before(ctx); err != nil {
		return err
	}
	if err = runBuildStage(ctx, id, "发布代码文件", func(ctx context.Context) error {
		for name, file := range preview.Views {
			if name == "source.sql" {
				continue
			}
			if _, err := manifest.publish(name, file, logicScope); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	if err = after(ctx); err != nil {
		return err
	}
	file := preview.Views["source.sql"]
	if file == nil {
		return nil
	}
	return runBuildStage(ctx, id, "发布并导入菜单", func(ctx context.Context) error {
		content, err := manifest.publish("source.sql", file, logicScope)
		if err != nil || content == "" {
			return err
		}
		if err = dbutil.ImportBuildMenus(ctx, g.DB(), id, content); err != nil {
			return gerror.Newf("导入生成菜单 SQL 失败：%s", gerror.Current(err))
		}
		key, err := artifactKey(file.Path)
		if err != nil {
			return err
		}
		key = manifest.existingKey(key)
		a := manifest.Files[key]
		a.MenuPending = false
		manifest.Files[key] = a
		return manifest.save()
	})
}

func shouldWriteBuildFile(file *sysin.GenFile) bool {
	return file != nil && (file.Meth == consts.GenCodesBuildMethCreate || file.Meth == consts.GenCodesBuildMethCover)
}

// inspectBuild 同时返回执行结果和清理权限，历史记录的候选路径仅供核对。
func (s *sSysGenCodes) inspectBuild(ctx context.Context, row *sysin.GenCodesViewModel) error {
	return s.inspectBuildWithRefresh(ctx, row, true)
}

// inspectBuildSummary 核验列表行。列表查询已经拿到了配置记录，持有记录锁后无需再次读取同一行；
// 删除和详情仍通过 inspectBuild 强制刷新，避免把列表快照当成清理依据。
func (s *sSysGenCodes) inspectBuildSummary(ctx context.Context, row *sysin.GenCodesViewModel) error {
	return s.inspectBuildWithRefresh(ctx, row, false)
}

func (s *sSysGenCodes) inspectBuildWithRefresh(ctx context.Context, row *sysin.GenCodesViewModel, refresh bool) error {
	row.GenCodesBuildInfo = sysin.GenCodesBuildInfo{ModifiedFiles: []sysin.GenCodesModifiedFile{}}
	lock := generationLock(row.Id)
	locked, err := lock.TryLock()
	if err != nil {
		return gerror.Wrap(err, "读取生成任务状态失败")
	}
	if !locked {
		row.Status = consts.GenCodesStatusRunning
		row.BuildStatusLabel = consts.GenCodesStatusNameMap[row.Status]
		row.Building = true
		row.BuildMessage = "代码正在生成，请等待完成后再操作"
		row.CleanupMessage = row.BuildMessage
		return nil
	}
	defer lock.Close()
	return s.inspectLockedBuild(ctx, row, refresh)
}

func (s *sSysGenCodes) inspectLockedBuild(ctx context.Context, row *sysin.GenCodesViewModel, refresh bool) error {
	defer func() {
		row.BuildStatusLabel = consts.GenCodesStatusNameMap[row.Status]
		if row.Status == consts.GenCodesStatusRunning && !row.Building {
			row.BuildStatusLabel = "结果待确认"
		}
		if row.BuildFiles > 0 {
			if label, ok := consts.GenCodesExistingFilesStatusNameMap[row.Status]; ok {
				row.BuildStatusLabel = label
			}
		}
	}()
	if refresh {
		// 详情、删除和其他单条操作必须持锁后重新读取记录。
		var latest entity.SysGenCodes
		if err := dao.SysGenCodes.Ctx(ctx).Where(dao.SysGenCodes.Columns().Id, row.Id).Scan(&latest); err != nil {
			return err
		}
		if latest.Id == 0 {
			return gerror.New("生成配置不存在")
		}
		row.SysGenCodes = latest
	} else if row.Id <= 0 {
		return gerror.New("生成配置不存在")
	}
	if row.Status == consts.GenCodesStatusRunning {
		// 锁只能判断当前任务是否仍被观察到，不能证明上次执行失败。
		// 热重启和并发查询期间保持查询只读，终态仅由生成任务写入。
		row.BuildMessage = "当前未检测到生成任务，但上次结果尚未确认；请核对服务日志和已有文件，确认中断后可重新提交"
	}
	row.BuildSucceeded = row.Status == consts.GenCodesStatusOk
	files, err := inspectBuildArtifacts(row.Id)
	if err != nil {
		row.CleanupMessage = fmt.Sprintf("无法核实产物清单：%v", err)
		return nil
	}
	if files.Manifest {
		row.BuildFiles = files.Owned + len(files.ModifiedFiles) + files.Protected
		row.ModifiedFiles = files.ModifiedFiles
		menus, menuErr := dbutil.InspectBuildMenus(ctx, g.DB(), row.Id)
		if menuErr != nil {
			row.CleanupMessage = fmt.Sprintf("菜单归属核对未通过：%v", menuErr)
			return nil
		}
		if len(files.ModifiedFiles) > 0 {
			row.CanConfirmCleanBuild = true
			row.CleanupMessage = fmt.Sprintf("将清理 %d 个生成文件和 %d 个菜单，其中 %d 个文件已修改。保留 %d 个既有文件，另有 %d 个归属文件已不存在。", files.Owned+len(files.ModifiedFiles), menus, len(files.ModifiedFiles), files.Protected, files.Missing)
			return nil
		}
		row.CanCleanBuild = true
		row.CleanupMessage = fmt.Sprintf("可清理 %d 个文件、%d 个菜单；保留 %d 个既有文件，另有 %d 个归属文件已不存在。", files.Owned, menus, files.Protected, files.Missing)
		return nil
	}
	if row.GenType != consts.GenCodesTypeCurd && row.GenType != consts.GenCodesTypeTree {
		row.CanDeleteConfig = row.Status == consts.GenCodesStatusWait
		row.CleanupMessage = "此生成类型不支持自动清理产物"
		return nil
	}
	paths, err := s.getBuildFiles(ctx, &row.SysGenCodes)
	if err != nil {
		row.BuildMessage = gerror.Current(err).Error()
		row.CleanupMessage = "无法核实生成目录：" + row.BuildMessage
		return nil
	}
	for _, path := range paths {
		if _, statErr := os.Lstat(path); statErr == nil {
			row.BuildFiles++
		} else if !os.IsNotExist(statErr) {
			row.CleanupMessage = "无法核实生成文件：" + statErr.Error()
			return nil
		}
	}
	row.CanDeleteConfig = row.Status == consts.GenCodesStatusWait
	row.CleanupMessage = "缺少生成时的归属清单，已有文件和菜单需手动核对。"
	if row.CanDeleteConfig {
		menus, err := dbutil.InspectBuildMenus(ctx, g.DB(), row.Id)
		if err != nil {
			row.CanDeleteConfig = false
			row.CleanupMessage = fmt.Sprintf("无法核实菜单归属：%v", err)
		} else if menus > 0 {
			row.CanDeleteConfig = false
			row.CleanupMessage = "数据库仍有归属菜单，请先恢复生成文件清单再清理。"
		} else {
			row.CleanupMessage += "可仅删除配置。"
		}
	}
	if row.BuildMessage == "" {
		switch row.Status {
		case consts.GenCodesStatusWait:
			if row.BuildFiles > 0 {
				row.BuildMessage = "检测到已有生成文件，上次完成状态未确认；可提交生成补全，默认保留已存在文件"
			}
		case consts.GenCodesStatusFail:
			row.BuildMessage = "上次生成未完整完成，可能已有部分文件；请查看生成错误并重试"
		case consts.GenCodesStatusOk:
			if row.BuildFiles < len(paths) {
				row.BuildMessage = "生成成功记录对应的部分文件已缺失，请检查或重新生成"
			}
		}
	}
	return nil
}

func loadGenerationTemplate(ctx context.Context, record *entity.SysGenCodes) (*model.GenerateConfig, *model.GenerateAppCrudTemplate, error) {
	if record.GenType != consts.GenCodesTypeCurd && record.GenType != consts.GenCodesTypeTree {
		return nil, nil, nil
	}
	config, err := service.SysConfig().GetLoadGenerate(ctx)
	if err != nil {
		return nil, nil, gerror.Wrap(err, "加载生成配置失败")
	}
	index := record.GenTemplate
	if config == nil || index < 0 || index >= len(config.Application.Crud.Templates) || config.Application.Crud.Templates[index] == nil {
		return nil, nil, gerror.New("生成模板不存在")
	}
	return config, config.Application.Crud.Templates[index], nil
}
