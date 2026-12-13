package service

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	v1 "hotgo/addons/im/api/api/im/v1"
	"hotgo/addons/im/model/input/imin"
	"hotgo/internal/library/hgorm/handler"
)

type (
	IApiIm interface {
		ConversationList(context.Context, *v1.ConversationListReq) (*v1.ConversationListRes, error)
		AddFriend(context.Context, *v1.AddFriendReq) (*v1.AddFriendRes, error)
		CreateGroup(context.Context, *v1.CreateGroupReq) (*v1.CreateGroupRes, error)
		ContactList(context.Context, *v1.ContactListReq) (*v1.ContactListRes, error)
		GroupList(context.Context, *v1.GroupListReq) (*v1.GroupListRes, error)
		OpenConversation(context.Context, *v1.OpenConversationReq) (*v1.OpenConversationRes, error)
		InviteGroup(context.Context, *v1.InviteGroupReq) (*v1.InviteGroupRes, error)
		GroupMemberList(context.Context, *v1.GroupMemberListReq) (*v1.GroupMemberListRes, error)
		MessageList(context.Context, *v1.MessageListReq) (*v1.MessageListRes, error)
	}
	IImConversation interface {
		Model(context.Context, ...*handler.Option) *gdb.Model
		List(context.Context, *imin.ConversationListInp) ([]*imin.ConversationListModel, int, error)
		Export(context.Context, *imin.ConversationListInp) error
		Edit(context.Context, *imin.ConversationEditInp) error
		Delete(context.Context, *imin.ConversationDeleteInp) error
		View(context.Context, *imin.ConversationViewInp) (*imin.ConversationViewModel, error)
	}
	IImGroup interface {
		Model(context.Context, ...*handler.Option) *gdb.Model
		List(context.Context, *imin.GroupListInp) ([]*imin.GroupListModel, int, error)
		Export(context.Context, *imin.GroupListInp) error
		Edit(context.Context, *imin.GroupEditInp) error
		Delete(context.Context, *imin.GroupDeleteInp) error
		View(context.Context, *imin.GroupViewInp) (*imin.GroupViewModel, error)
		Status(context.Context, *imin.GroupStatusInp) error
	}
	IImMessage interface {
		Model(context.Context, ...*handler.Option) *gdb.Model
		List(context.Context, *imin.MessageListInp) ([]*imin.MessageListModel, int, error)
		Export(context.Context, *imin.MessageListInp) error
		Edit(context.Context, *imin.MessageEditInp) error
		Delete(context.Context, *imin.MessageDeleteInp) error
		View(context.Context, *imin.MessageViewInp) (*imin.MessageViewModel, error)
		Status(context.Context, *imin.MessageStatusInp) error
	}
)

var (
	localApiIm          IApiIm
	localImConversation IImConversation
	localImGroup        IImGroup
	localImMessage      IImMessage
)

func ApiIm() IApiIm                            { return localApiIm }
func RegisterApiIm(v IApiIm)                   { localApiIm = v }
func ImConversation() IImConversation          { return localImConversation }
func RegisterImConversation(v IImConversation) { localImConversation = v }
func ImGroup() IImGroup                        { return localImGroup }
func RegisterImGroup(v IImGroup)               { localImGroup = v }
func ImMessage() IImMessage                    { return localImMessage }
func RegisterImMessage(v IImMessage)           { localImMessage = v }
