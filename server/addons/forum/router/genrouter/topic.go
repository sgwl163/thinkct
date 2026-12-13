package genrouter

import "hotgo/addons/forum/controller/admin/sys"

func init() { LoginRequiredRouter = append(LoginRequiredRouter, sys.ForumTopic) }
