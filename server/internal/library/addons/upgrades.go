package addons

import (
	"context"
	"database/sql"
	"errors"
	"golang.org/x/mod/semver"
	"strings"
)

// UpgradeStep is compiled into the module. Apply must be idempotent because MySQL DDL commits independently.
type UpgradeStep struct {
	Version string
	Apply   func(context.Context, *sql.Conn) error
}

func UpgradePlan(m Module, from string) ([]UpgradeStep, error) {
	version := func(s string) string { return "v" + strings.TrimPrefix(s, "v") }
	target := version(m.GetSkeleton().Version)
	start := version(from)
	if !semver.IsValid(start) || !semver.IsValid(target) || semver.Compare(start, target) >= 0 {
		return nil, errors.New("升级要求目标版本高于安装版本，请检查版本号")
	}
	provider, ok := m.(interface{ Upgrades() []UpgradeStep })
	if !ok {
		return nil, nil
	}
	var plan []UpgradeStep
	last := ""
	for _, step := range provider.Upgrades() {
		v := version(step.Version)
		if step.Apply == nil || !semver.IsValid(v) || semver.Compare(v, last) <= 0 || semver.Compare(v, target) > 0 {
			return nil, errors.New("插件升级步骤必须按版本递增且不超过发布版本")
		}
		last = v
		if semver.Compare(v, start) > 0 {
			plan = append(plan, step)
		}
	}
	return plan, nil
}
