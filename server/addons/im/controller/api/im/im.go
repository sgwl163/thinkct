package im

import (
	"context"
	v1 "hotgo/addons/im/api/api/im/v1"
	"hotgo/addons/im/service"
)

type ControllerV1 struct{}

func (c *ControllerV1) ConversationList(ctx context.Context, req *v1.ConversationListReq) (*v1.ConversationListRes, error) {
	return service.ApiIm().ConversationList(ctx, req)
}
func (c *ControllerV1) MessageList(ctx context.Context, req *v1.MessageListReq) (*v1.MessageListRes, error) {
	return service.ApiIm().MessageList(ctx, req)
}
func (c *ControllerV1) AddFriend(ctx context.Context, req *v1.AddFriendReq) (*v1.AddFriendRes, error) {
	return service.ApiIm().AddFriend(ctx, req)
}
func (c *ControllerV1) CreateGroup(ctx context.Context, req *v1.CreateGroupReq) (*v1.CreateGroupRes, error) {
	return service.ApiIm().CreateGroup(ctx, req)
}
func (c *ControllerV1) ContactList(ctx context.Context, req *v1.ContactListReq) (*v1.ContactListRes, error) {
	return service.ApiIm().ContactList(ctx, req)
}
func (c *ControllerV1) GroupList(ctx context.Context, req *v1.GroupListReq) (*v1.GroupListRes, error) {
	return service.ApiIm().GroupList(ctx, req)
}
func (c *ControllerV1) OpenConversation(ctx context.Context, req *v1.OpenConversationReq) (*v1.OpenConversationRes, error) {
	return service.ApiIm().OpenConversation(ctx, req)
}
func (c *ControllerV1) InviteGroup(ctx context.Context, req *v1.InviteGroupReq) (*v1.InviteGroupRes, error) {
	return service.ApiIm().InviteGroup(ctx, req)
}
func (c *ControllerV1) GroupMemberList(ctx context.Context, req *v1.GroupMemberListReq) (*v1.GroupMemberListRes, error) {
	return service.ApiIm().GroupMemberList(ctx, req)
}
