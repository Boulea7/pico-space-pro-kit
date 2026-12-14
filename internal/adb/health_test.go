package adb

import (
	"context"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func TestAppEventInterval(t *testing.T) {
	r := cli.NewFakeRunner()
	r.StubContains("logcat -d", cli.CmdResult{Stdout: `1800000000.999 1 1 I am_crash: [0,1,dev.test.app,1]
1800000001.000 1 1 I am_crash: [0,1,dev.test.app:worker,1]
1800000001.100 1 1 I am_anr  : [0,1,dev.test.app,1]
1800000001.200 1 1 I am_crash: [0,1,dev.test.app2,1]
1800000002.000 1 1 I am_anr  : [0,1,dev.test.app,1]`}, nil)
	c, a, err := NewClient(r, "").AppEvents(context.Background(), "dev.test.app", "1800000001.000", "1800000002.000")
	if err != nil || c != 1 || a != 1 {
		t.Fatalf("crashes %d, ANRs %d, err %v", c, a, err)
	}
}
