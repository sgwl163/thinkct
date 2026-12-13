package sys

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofrs/flock"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/text/gstr"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/addons"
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
		if id == 0 {
			return nil, gerror.New("插件或代码生成正在操作，请稍后重试")
		}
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
		if !template.IsAddon && gstr.InArray(autoOps, "runDao") {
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
	_, template, err := resolveGeneration(ctx, &row.SysGenCodes, &row.GenCodesBuildInfo)
	if err != nil {
		row.BuildMessage = err.Error()
		row.CleanupMessage = "无法核实生成模板：" + err.Error()
		return nil
	}
	if row.SuggestedAddonName != "" {
		row.CleanupMessage = "请先核对推荐插件并保存生成配置，再执行清理"
		return nil
	}
	files, err := inspectBuildArtifacts(row.Id)
	if err != nil {
		row.CleanupMessage = fmt.Sprintf("无法核实产物清单：%v", err)
		return nil
	}
	if files.Manifest {
		row.BuildFiles = files.Owned + len(files.ModifiedFiles) + files.Protected
		row.ModifiedFiles = files.ModifiedFiles
		menus := 0
		if row.AddonName == "" || files.HasMenuSQL {
			var menuErr error
			menus, menuErr = dbutil.InspectBuildMenus(ctx, g.DB(), row.Id)
			if menuErr != nil {
				row.CleanupMessage = fmt.Sprintf("菜单归属核对未通过：%v", menuErr)
				return nil
			}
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
	paths, err := generationFiles(&row.SysGenCodes, template)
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
	// 表单可能丢弃不认识的 options 字段；已有记录的模板身份只信任持久化值。
	if record.Id > 0 {
		var saved entity.SysGenCodes
		if err := dao.SysGenCodes.Ctx(ctx).Where(dao.SysGenCodes.Columns().Id, record.Id).Scan(&saved); err != nil {
			return nil, nil, gerror.Wrap(err, "读取原生成配置失败")
		}
		if saved.Id == 0 {
			return nil, nil, gerror.New("生成配置不存在")
		}
		if saved.GenType != record.GenType {
			return nil, nil, gerror.New("不能更改已有记录的生成类型")
		}
		config, t, err := resolveGeneration(ctx, &saved, nil)
		if err != nil || t == nil {
			return config, t, err
		}
		if record.AddonName != "" && record.AddonName != saved.AddonName {
			return nil, nil, gerror.New("插件名称与原生成配置不匹配")
		}
		record.AddonName, record.GenTemplate = saved.AddonName, saved.GenTemplate
		if err = setGenerationIdentity(record, t); err != nil {
			return nil, nil, err
		}
		return config, t, nil
	}
	if record.Options != nil && record.Options.Contains("generationTemplate") {
		return nil, nil, gerror.New("新建配置请使用模板选项，不要指定历史模板标识")
	}
	config, template, err := resolveGeneration(ctx, record, nil)
	if err != nil || template == nil || !template.IsAddon {
		return config, template, err
	}
	// 新配置只绑定当前已注册的插件，历史记录仍按保存的模板身份解析。
	for _, addon := range addons.GetSkeletons() {
		if addon.Name == record.AddonName {
			return config, template, nil
		}
	}
	return nil, nil, gerror.New("请选择已注册的插件")
}

func resolveGeneration(ctx context.Context, record *entity.SysGenCodes, info *sysin.GenCodesBuildInfo) (*model.GenerateConfig, *model.GenerateAppCrudTemplate, error) {
	if record.GenType != consts.GenCodesTypeCurd && record.GenType != consts.GenCodesTypeTree {
		return nil, nil, nil
	}
	config, err := service.SysConfig().GetLoadGenerate(ctx)
	if err != nil {
		return nil, nil, gerror.Wrap(err, "加载生成配置失败")
	}
	var manifest *buildArtifactManifest
	candidate := *record
	if record.Id > 0 {
		manifest, err = loadBuildArtifacts(record.Id)
		if err != nil {
			return nil, nil, err
		}
		if candidate.AddonName == "" && (record.Options == nil || !record.Options.Contains("generationTemplate")) {
			candidate.AddonName, err = ownedAddonName(manifest)
			if err != nil {
				return nil, nil, err
			}
		}
	}
	template, id, err := views.ResolveCrudTemplate(config, &candidate)
	if err != nil {
		return nil, nil, err
	}
	if manifest != nil {
		if err = verifyTemplateArtifacts(manifest, id); err != nil {
			return nil, nil, err
		}
		if info != nil && manifest.present {
			data, err := json.Marshal(manifest.Files)
			if err != nil {
				return nil, nil, err
			}
			info.TemplateFingerprint = fmt.Sprintf("%x", sha256.Sum256(data))
		}
	}
	if candidate.AddonName != record.AddonName {
		if info != nil {
			info.SuggestedAddonName = candidate.AddonName
		} else {
			record.AddonName = candidate.AddonName
		}
	}
	if info != nil {
		info.TemplateKey = id.Key
		info.LayoutVersion = id.Version
		info.TemplateMigrationPending = record.Options == nil || !record.Options.Contains("generationTemplate")
	}
	return config, template, nil
}

// ownedAddonName 只从仍可验证摘要的插件源码推断，不依据插件组名或共享 SQL 猜测。
func ownedAddonName(m *buildArtifactManifest) (string, error) {
	name := ""
	for path, file := range m.Files {
		rest, ok := strings.CutPrefix(path, "addons/")
		if !ok || file.Hash == "" {
			continue
		}
		addon, _, ok := strings.Cut(rest, "/")
		if !ok {
			continue
		}
		state, _, err := file.state(path)
		if err != nil {
			return "", err
		}
		if state != "owned" {
			continue
		}
		if name != "" && name != addon {
			return "", gerror.New("历史产物属于多个插件，请核对生成配置")
		}
		name = addon
	}
	return name, nil
}

func verifyTemplateArtifacts(m *buildArtifactManifest, id views.TemplateIdentity) error {
	for path, file := range m.Files {
		if file.LogicScope != nil && *file.LogicScope != id.Addon {
			return gerror.New("产物服务范围与生成模板不匹配")
		}
		// 旧版 SQL 可能位于共享目录，只能按清单和摘要处理，不能据此猜测插件。
		if strings.HasPrefix(path, "storage/data/generate/") && !strings.HasPrefix(path, "storage/data/generate/addons/") {
			continue
		}
		scope := ""
		for _, root := range []string{"addons/", "../web/src/api/addons/", "../web/src/views/addons/", "storage/data/generate/addons/"} {
			if rest, ok := strings.CutPrefix(path, root); ok {
				var scoped bool
				scope, _, scoped = strings.Cut(rest, "/")
				if !scoped && root == "storage/data/generate/addons/" && id.Addon != "" {
					scope = id.Addon
				}
				break
			}
		}
		if scope != id.Addon {
			return gerror.Newf("产物 %s 与生成模板范围不一致，请核对历史记录", path)
		}
	}
	return nil
}
