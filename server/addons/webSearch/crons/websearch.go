package crons

import (
	"context"

	"hotgo/addons/webSearch/logic/sys"
	"hotgo/internal/library/cron"
)

func init() { cron.Register(&webSearchWorker{}) }

type webSearchWorker struct{}

func (*webSearchWorker) GetName() string { return "webSearchWorker" }
func (*webSearchWorker) Execute(ctx context.Context, _ *cron.Parser) error {
	return sys.RunWebSearchWorker(ctx)
}
