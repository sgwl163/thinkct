package forum

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// Forum schema uses MySQL DDL and is executed statement-by-statement before installation.
var forumSchemaStatements = []string{
	"CREATE TABLE IF NOT EXISTS `hg_forum_category` (\n    `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '板块ID',\n    `pid` bigint unsigned NOT NULL DEFAULT '0' COMMENT '上级板块ID',\n    `name` varchar(100) NOT NULL COMMENT '板块名称',\n    `description` varchar(500) NOT NULL DEFAULT '' COMMENT '板块简介',\n    `image` varchar(255) NOT NULL DEFAULT '' COMMENT '板块图标',\n    `sort` int NOT NULL DEFAULT '0' COMMENT '排序',\n    `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态:1正常,2禁用',\n    `topic_count` int unsigned NOT NULL DEFAULT '0' COMMENT '主题数量',\n    `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',\n    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',\n    PRIMARY KEY (`id`),\n    KEY `idx_pid_sort` (`pid`, `sort`),\n    KEY `idx_status_sort` (`status`, `sort`)\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='社区论坛板块表';",
	"CREATE TABLE IF NOT EXISTS `hg_forum_topic` (\n    `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主题ID',\n    `category_id` bigint unsigned NOT NULL COMMENT '板块ID',\n    `user_id` bigint unsigned NOT NULL COMMENT '发布用户ID',\n    `title` varchar(255) NOT NULL COMMENT '主题标题',\n    `keywords` varchar(500) NOT NULL DEFAULT '' COMMENT '主题关键词，英文逗号分隔',\n    `description` varchar(500) NOT NULL DEFAULT '' COMMENT '主题摘要',\n    `content` longtext NOT NULL COMMENT '主题内容',\n    `images` text NOT NULL COMMENT '主题图片，英文逗号分隔',\n    `status` varchar(32) NOT NULL DEFAULT 'normal' COMMENT '状态:normal,pending,rejected,hidden,closed',\n    `is_top` tinyint NOT NULL DEFAULT '0' COMMENT '是否置顶:0否,1是',\n    `is_essence` tinyint NOT NULL DEFAULT '0' COMMENT '是否精华:0否,1是',\n    `comment_count` int unsigned NOT NULL DEFAULT '0' COMMENT '评论数量',\n    `like_count` int unsigned NOT NULL DEFAULT '0' COMMENT '点赞数量',\n    `favorite_count` int unsigned NOT NULL DEFAULT '0' COMMENT '收藏数量',\n    `view_count` int unsigned NOT NULL DEFAULT '0' COMMENT '浏览数量',\n    `last_reply_user_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '最后回复用户ID',\n    `last_reply_at` datetime DEFAULT NULL COMMENT '最后回复时间',\n    `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',\n    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',\n    `deleted_at` datetime DEFAULT NULL COMMENT '删除时间',\n    PRIMARY KEY (`id`),\n    KEY `idx_category_status_top_created_at` (`category_id`, `status`, `is_top`, `created_at`),\n    KEY `idx_user_created_at` (`user_id`, `created_at`),\n    KEY `idx_status_last_reply_at` (`status`, `last_reply_at`)\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='社区论坛主题表';",
	"CREATE TABLE IF NOT EXISTS `hg_forum_comment` (\n    `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '评论ID',\n    `topic_id` bigint unsigned NOT NULL COMMENT '主题ID',\n    `user_id` bigint unsigned NOT NULL COMMENT '评论用户ID',\n    `parent_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '父评论ID',\n    `reply_user_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '被回复用户ID',\n    `content` varchar(2000) NOT NULL COMMENT '评论内容',\n    `status` varchar(32) NOT NULL DEFAULT 'normal' COMMENT '状态:normal,pending,rejected,hidden',\n    `like_count` int unsigned NOT NULL DEFAULT '0' COMMENT '点赞数量',\n    `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',\n    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',\n    `deleted_at` datetime DEFAULT NULL COMMENT '删除时间',\n    PRIMARY KEY (`id`),\n    KEY `idx_topic_status_created_at` (`topic_id`, `status`, `created_at`),\n    KEY `idx_parent_created_at` (`parent_id`, `created_at`),\n    KEY `idx_user_created_at` (`user_id`, `created_at`)\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='社区论坛评论表';",
	"CREATE TABLE IF NOT EXISTS `hg_forum_interaction` (\n    `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '互动ID',\n    `target_type` varchar(32) NOT NULL COMMENT '互动对象类型:topic,comment',\n    `target_id` bigint unsigned NOT NULL COMMENT '互动对象ID',\n    `user_id` bigint unsigned NOT NULL COMMENT '用户ID',\n    `action_type` varchar(32) NOT NULL COMMENT '互动类型:like,favorite',\n    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',\n    PRIMARY KEY (`id`),\n    UNIQUE KEY `uk_target_user_action` (`target_type`, `target_id`, `user_id`, `action_type`),\n    KEY `idx_target_action` (`target_type`, `target_id`, `action_type`),\n    KEY `idx_user_created_at` (`user_id`, `created_at`)\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='社区论坛互动表';",
	"CREATE TABLE IF NOT EXISTS `hg_forum_user_follow` (\n    `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '关注ID',\n    `user_id` bigint unsigned NOT NULL COMMENT '关注用户ID',\n    `follow_user_id` bigint unsigned NOT NULL COMMENT '被关注用户ID',\n    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '关注时间',\n    PRIMARY KEY (`id`),\n    UNIQUE KEY `uk_user_follow_user` (`user_id`, `follow_user_id`),\n    KEY `idx_follow_user_created_at` (`follow_user_id`, `created_at`),\n    KEY `idx_user_created_at` (`user_id`, `created_at`)\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='社区论坛用户关注表';",
	"CREATE TABLE IF NOT EXISTS `hg_forum_report` (\n    `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '举报ID',\n    `target_type` varchar(32) NOT NULL COMMENT '举报对象类型:topic,comment',\n    `target_id` bigint unsigned NOT NULL COMMENT '举报对象ID',\n    `user_id` bigint unsigned NOT NULL COMMENT '举报用户ID',\n    `reason` varchar(100) NOT NULL COMMENT '举报原因',\n    `description` varchar(1000) NOT NULL DEFAULT '' COMMENT '补充说明',\n    `status` varchar(32) NOT NULL DEFAULT 'pending' COMMENT '处理状态:pending,processed,rejected',\n    `handled_by` bigint unsigned NOT NULL DEFAULT '0' COMMENT '处理管理员ID',\n    `handled_at` datetime DEFAULT NULL COMMENT '处理时间',\n    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',\n    PRIMARY KEY (`id`),\n    KEY `idx_target` (`target_type`, `target_id`),\n    KEY `idx_user_created_at` (`user_id`, `created_at`),\n    KEY `idx_status_created_at` (`status`, `created_at`)\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='社区论坛举报表';",
}

// EnsureSchema creates missing forum tables before the addon installation transaction.
func (m *module) EnsureSchema(ctx context.Context) error {
	driver := g.DB().GetConfig().Type
	if driver != "mysql" {
		return gerror.New("forum addon currently supports MySQL schema installation only")
	}
	for _, statement := range forumSchemaStatements {
		if _, err := g.DB().Exec(ctx, statement); err != nil {
			return gerror.Wrap(err, "install forum schema failed")
		}
	}
	return nil
}

// 旧表可能缺少新版字段，等增量步骤完成后再检查。
func (m *module) ValidateSchema(ctx context.Context) error {
	tables := m.Manifest().Tables
	requiredColumns := map[string][]string{
		"hg_forum_category":    {"id", "pid", "name", "description", "image", "sort", "status", "topic_count", "updated_at", "created_at"},
		"hg_forum_topic":       {"id", "category_id", "user_id", "title", "keywords", "description", "content", "images", "status", "is_top", "is_essence", "comment_count", "like_count", "favorite_count", "view_count", "last_reply_user_id", "last_reply_at", "updated_at", "created_at", "deleted_at"},
		"hg_forum_comment":     {"id", "topic_id", "user_id", "parent_id", "reply_user_id", "content", "status", "like_count", "updated_at", "created_at", "deleted_at"},
		"hg_forum_interaction": {"id", "target_type", "target_id", "user_id", "action_type", "created_at"},
		"hg_forum_user_follow": {"id", "user_id", "follow_user_id", "created_at"},
		"hg_forum_report":      {"id", "target_type", "target_id", "user_id", "reason", "description", "status", "handled_by", "handled_at", "created_at"},
	}
	requiredIndexes := map[string][]string{
		"hg_forum_category":    {"PRIMARY", "idx_pid_sort", "idx_status_sort"},
		"hg_forum_topic":       {"PRIMARY", "idx_category_status_top_created_at", "idx_user_created_at", "idx_status_last_reply_at"},
		"hg_forum_comment":     {"PRIMARY", "idx_topic_status_created_at", "idx_parent_created_at", "idx_user_created_at"},
		"hg_forum_interaction": {"PRIMARY", "uk_target_user_action", "idx_target_action", "idx_user_created_at"},
		"hg_forum_user_follow": {"PRIMARY", "uk_user_follow_user", "idx_follow_user_created_at", "idx_user_created_at"},
		"hg_forum_report":      {"PRIMARY", "idx_target", "idx_user_created_at", "idx_status_created_at"},
	}
	for _, table := range tables {
		if len(requiredColumns[table]) == 0 {
			return gerror.Newf("论坛表 %s 缺少字段声明", table)
		}
		fields, err := g.DB().TableFields(ctx, table)
		if err != nil {
			return gerror.Wrapf(err, "inspect forum table %s failed", table)
		}
		for _, column := range requiredColumns[table] {
			if _, ok := fields[column]; !ok {
				return gerror.Newf("forum table %s has incompatible schema: missing column %s", table, column)
			}
		}
		indexes, err := g.DB().GetAll(ctx, "SELECT DISTINCT INDEX_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?", table)
		if err != nil {
			return gerror.Wrapf(err, "inspect forum table %s indexes failed", table)
		}
		indexNames := make(map[string]struct{}, len(indexes))
		for _, index := range indexes {
			indexNames[index["INDEX_NAME"].String()] = struct{}{}
		}
		for _, index := range requiredIndexes[table] {
			if _, ok := indexNames[index]; !ok {
				return gerror.Newf("forum table %s has incompatible schema: missing index %s", table, index)
			}
		}
	}
	return nil
}
