package sys

import (
	"strings"
	"testing"

	"hotgo/internal/model/input/sysin"
)

func TestGenerationConfigIDs(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input any
		want  int
	}{
		{"single", 31, 1},
		{"batch", []any{float64(31), float64(32)}, 2},
		{"duplicate", []int64{31, 31}, 1},
		{"empty", []int64{}, 0},
		{"missing", nil, 0},
		{"zero", []int64{31, 0}, 0},
		{"fraction", []any{2.5}, 0},
		{"invalid", "other", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ids, err := generationConfigIDs(tc.input)
			if len(ids) != tc.want || (err != nil) != (tc.want == 0) {
				t.Fatalf("IDs %v, error %v", ids, err)
			}
		})
	}
}

func TestGenerationDeleteReleasesEarlierLocksOnContention(t *testing.T) {
	artifactTestRoot(t)
	const first, busy = 31, 32
	lock, err := lockGenerationRecord(busy)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()

	err = NewSysGenCodes().Delete(t.Context(), &sysin.GenCodesDeleteInp{Id: []int64{first, busy}})
	if err == nil || !strings.Contains(err.Error(), "生成配置正在使用") {
		t.Fatalf("expected lock conflict before database access, got %v", err)
	}
	for _, id := range []int64{first, 0} {
		lock := generationLock(id)
		if acquired, err := lock.TryLock(); err != nil || !acquired {
			t.Fatalf("lock %d still held: %v", id, err)
		}
		lock.Close()
	}
}

func TestGenerationProjectLockBlocksAddonAndCRUD(t *testing.T) {
	artifactTestRoot(t)
	lock := generationLock(0)
	if acquired, err := lock.TryLock(); err != nil || !acquired {
		t.Fatalf("cannot hold project lock: %v", err)
	}
	defer lock.Close()

	if err := NewSysGenCodes().Build(t.Context(), &sysin.GenCodesBuildInp{}); err == nil || !strings.Contains(err.Error(), "已有代码生成任务") {
		t.Fatalf("CRUD generation did not stop at the project lock: %v", err)
	}
	if err := (&sSysAddons{}).Build(t.Context(), &sysin.AddonsBuildInp{}); err == nil || !strings.Contains(err.Error(), "插件或代码生成正在操作") {
		t.Fatalf("addon generation did not stop at the project lock: %v", err)
	}
}
