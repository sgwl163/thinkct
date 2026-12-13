package service

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	v1 "hotgo/addons/openai/api/api/openai/v1"
	"hotgo/addons/openai/model/entity"
	"hotgo/addons/openai/model/input/openaiin"
	"hotgo/internal/library/hgorm/handler"
)

type (
	IOpenai interface {
		DrawSubmit(context.Context, *v1.DrawTaskSubmitReq) (*v1.DrawTaskSubmitRes, error)
		DrawAction(context.Context, *v1.DrawTaskActionReq) (*v1.DrawTaskActionRes, error)
		DrawPromptTranslate(context.Context, *v1.DrawPromptTranslateReq) (*v1.DrawPromptTranslateRes, error)
		DrawPromptEnrich(context.Context, *v1.DrawPromptEnrichReq) (*v1.DrawPromptEnrichRes, error)
		DrawDelete(context.Context, *v1.DrawTaskDeleteReq) (*v1.DrawTaskDeleteRes, error)
		DrawList(context.Context, *v1.DrawTaskListReq) (*v1.DrawTaskListRes, error)
		DrawSquare(context.Context, *v1.DrawSquareListReq) (*v1.DrawSquareListRes, error)
		DrawDetail(context.Context, *v1.DrawDetailReq) (*v1.DrawDetailRes, error)
		MusicSubmit(context.Context, *v1.MusicTaskSubmitReq) (*v1.MusicTaskSubmitRes, error)
		MusicList(context.Context, *v1.MusicTaskListReq) (*v1.MusicTaskListRes, error)
		MusicSquare(context.Context, *v1.MusicSquareListReq) (*v1.MusicSquareListRes, error)
		MusicDetail(context.Context, *v1.MusicDetailReq) (*v1.MusicDetailRes, error)
		MusicDelete(context.Context, *v1.MusicTaskDeleteReq) (*v1.MusicTaskDeleteRes, error)
		FolderList(context.Context, *v1.FolderListReq) ([]*entity.OpenaiChatFolder, error)
		FolderEdit(context.Context, *v1.FolderEditReq) error
		FolderDelete(context.Context, *v1.FolderDeleteReq) error
		SessionList(context.Context, *v1.SessionListReq) ([]*entity.OpenaiChatSession, error)
		SessionEdit(context.Context, *v1.SessionEditReq) (*v1.SessionEditRes, error)
		SessionDelete(context.Context, *v1.SessionDeleteReq) error
		SessionTop(context.Context, *v1.SessionTopReq) error
		SessionClear(context.Context, *v1.SessionClearReq) error
		SessionRename(context.Context, *v1.SessionRenameReq) error
		MessageList(context.Context, *v1.MessageListReq) (*v1.MessageListRes, error)
		UploadFile(context.Context, *v1.UploadFileReq) (string, error)
		ModelList(context.Context, *v1.ModelListReq) ([]v1.ModelItem, error)
		MessageSend(context.Context, *v1.MessageSendReq) (*v1.MessageSendRes, error)
		MessageDelete(context.Context, *v1.MessageDeleteReq) error
		MessageEdit(context.Context, *v1.MessageEditReq) error
		MessageFeedback(context.Context, *v1.MessageFeedbackReq) error
		MessageRegenerate(context.Context, *v1.MessageRegenerateReq) (*entity.OpenaiChatMessage, error)
		VideoSubmit(context.Context, *v1.VideoTaskSubmitReq) (*v1.VideoTaskSubmitRes, error)
		VideoList(context.Context, *v1.VideoTaskListReq) (*v1.VideoTaskListRes, error)
		VideoSquare(context.Context, *v1.VideoSquareListReq) (*v1.VideoSquareListRes, error)
		VideoDetail(context.Context, *v1.VideoDetailReq) (*v1.VideoDetailRes, error)
		VideoDelete(context.Context, *v1.VideoTaskDeleteReq) (*v1.VideoTaskDeleteRes, error)
	}
	IOpenaiApiGroup interface {
		Model(context.Context, ...*handler.Option) *gdb.Model
		List(context.Context, *openaiin.ApiGroupListInp) ([]*openaiin.ApiGroupListModel, int, error)
		Export(context.Context, *openaiin.ApiGroupListInp) error
		Edit(context.Context, *openaiin.ApiGroupEditInp) error
		Delete(context.Context, *openaiin.ApiGroupDeleteInp) error
		MaxSort(context.Context, *openaiin.ApiGroupMaxSortInp) (*openaiin.ApiGroupMaxSortModel, error)
		View(context.Context, *openaiin.ApiGroupViewInp) (*openaiin.ApiGroupViewModel, error)
		Status(context.Context, *openaiin.ApiGroupStatusInp) error
	}
	IOpenaiApiModel interface {
		Model(context.Context, ...*handler.Option) *gdb.Model
		List(context.Context, *openaiin.ApiModelListInp) ([]*openaiin.ApiModelListModel, int, error)
		Export(context.Context, *openaiin.ApiModelListInp) error
		Edit(context.Context, *openaiin.ApiModelEditInp) error
		Delete(context.Context, *openaiin.ApiModelDeleteInp) error
		MaxSort(context.Context, *openaiin.ApiModelMaxSortInp) (*openaiin.ApiModelMaxSortModel, error)
		View(context.Context, *openaiin.ApiModelViewInp) (*openaiin.ApiModelViewModel, error)
		Status(context.Context, *openaiin.ApiModelStatusInp) error
	}
	IOpenaiApp interface {
		Model(context.Context, ...*handler.Option) *gdb.Model
		List(context.Context, *openaiin.AppListInp) ([]*openaiin.AppListModel, int, error)
		Export(context.Context, *openaiin.AppListInp) error
		Edit(context.Context, *openaiin.AppEditInp) error
		Delete(context.Context, *openaiin.AppDeleteInp) error
		MaxSort(context.Context, *openaiin.AppMaxSortInp) (*openaiin.AppMaxSortModel, error)
		View(context.Context, *openaiin.AppViewInp) (*openaiin.AppViewModel, error)
		Status(context.Context, *openaiin.AppStatusInp) error
	}
	IOpenaiChatSession interface {
		Model(context.Context, ...*handler.Option) *gdb.Model
		List(context.Context, *openaiin.ChatSessionListInp) ([]*openaiin.ChatSessionListModel, int, error)
		Export(context.Context, *openaiin.ChatSessionListInp) error
		Edit(context.Context, *openaiin.ChatSessionEditInp) error
		Delete(context.Context, *openaiin.ChatSessionDeleteInp) error
		View(context.Context, *openaiin.ChatSessionViewInp) (*openaiin.ChatSessionViewModel, error)
		Status(context.Context, *openaiin.ChatSessionStatusInp) error
	}
	IOpenaiDrawTask interface {
		Model(context.Context, ...*handler.Option) *gdb.Model
		List(context.Context, *openaiin.DrawTaskListInp) ([]*openaiin.DrawTaskListModel, int, error)
		Export(context.Context, *openaiin.DrawTaskListInp) error
		Edit(context.Context, *openaiin.DrawTaskEditInp) error
		Delete(context.Context, *openaiin.DrawTaskDeleteInp) error
		View(context.Context, *openaiin.DrawTaskViewInp) (*openaiin.DrawTaskViewModel, error)
		Status(context.Context, *openaiin.DrawTaskStatusInp) error
	}
	IOpenaiMusicTask interface {
		Model(context.Context, ...*handler.Option) *gdb.Model
		List(context.Context, *openaiin.MusicTaskListInp) ([]*openaiin.MusicTaskListModel, int, error)
		Export(context.Context, *openaiin.MusicTaskListInp) error
		Edit(context.Context, *openaiin.MusicTaskEditInp) error
		Delete(context.Context, *openaiin.MusicTaskDeleteInp) error
		View(context.Context, *openaiin.MusicTaskViewInp) (*openaiin.MusicTaskViewModel, error)
		Status(context.Context, *openaiin.MusicTaskStatusInp) error
	}
	IOpenaiAppCategory interface {
		Model(context.Context, ...*handler.Option) *gdb.Model
		List(context.Context, *openaiin.OpenaiAppCategoryListInp) ([]*openaiin.OpenaiAppCategoryListModel, int, error)
		Export(context.Context, *openaiin.OpenaiAppCategoryListInp) error
		Edit(context.Context, *openaiin.OpenaiAppCategoryEditInp) error
		Delete(context.Context, *openaiin.OpenaiAppCategoryDeleteInp) error
		MaxSort(context.Context, *openaiin.OpenaiAppCategoryMaxSortInp) (*openaiin.OpenaiAppCategoryMaxSortModel, error)
		View(context.Context, *openaiin.OpenaiAppCategoryViewInp) (*openaiin.OpenaiAppCategoryViewModel, error)
		Status(context.Context, *openaiin.OpenaiAppCategoryStatusInp) error
	}
	IOpenaiVideoTask interface {
		Model(context.Context, ...*handler.Option) *gdb.Model
		List(context.Context, *openaiin.VideoTaskListInp) ([]*openaiin.VideoTaskListModel, int, error)
		Export(context.Context, *openaiin.VideoTaskListInp) error
		Edit(context.Context, *openaiin.VideoTaskEditInp) error
		Delete(context.Context, *openaiin.VideoTaskDeleteInp) error
		View(context.Context, *openaiin.VideoTaskViewInp) (*openaiin.VideoTaskViewModel, error)
		Status(context.Context, *openaiin.VideoTaskStatusInp) error
	}
)

var (
	api      IOpenai
	apiGroup IOpenaiApiGroup
	apiModel IOpenaiApiModel
	app      IOpenaiApp
	chat     IOpenaiChatSession
	draw     IOpenaiDrawTask
	music    IOpenaiMusicTask
	category IOpenaiAppCategory
	video    IOpenaiVideoTask
)

func Openai() IOpenai                                { return api }
func RegisterOpenai(v IOpenai)                       { api = v }
func OpenaiApiGroup() IOpenaiApiGroup                { return apiGroup }
func RegisterOpenaiApiGroup(v IOpenaiApiGroup)       { apiGroup = v }
func OpenaiApiModel() IOpenaiApiModel                { return apiModel }
func RegisterOpenaiApiModel(v IOpenaiApiModel)       { apiModel = v }
func OpenaiApp() IOpenaiApp                          { return app }
func RegisterOpenaiApp(v IOpenaiApp)                 { app = v }
func OpenaiChatSession() IOpenaiChatSession          { return chat }
func RegisterOpenaiChatSession(v IOpenaiChatSession) { chat = v }
func OpenaiDrawTask() IOpenaiDrawTask                { return draw }
func RegisterOpenaiDrawTask(v IOpenaiDrawTask)       { draw = v }
func OpenaiMusicTask() IOpenaiMusicTask              { return music }
func RegisterOpenaiMusicTask(v IOpenaiMusicTask)     { music = v }
func OpenaiAppCategory() IOpenaiAppCategory          { return category }
func RegisterOpenaiAppCategory(v IOpenaiAppCategory) { category = v }
func OpenaiVideoTask() IOpenaiVideoTask              { return video }
func RegisterOpenaiVideoTask(v IOpenaiVideoTask)     { video = v }
