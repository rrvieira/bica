package settings

import (
	"testing"

	"github.com/rrvieira/bica/internal/problems"
)

func TestCheck(t *testing.T) {
	if err := Defaults().Check(); err != nil {
		t.Errorf("the defaults = %v", err)
	}
	for days, valid := range map[int]bool{0: true, 1: true, MaxRetentionDays: true, -1: false, MaxRetentionDays + 1: false} {
		err := Settings{RetentionDays: days}.Check()
		if p, _ := problems.As(err); (err == nil) != valid || (!valid && p["retentionDays"] == "") {
			t.Errorf("%d days = %v", days, err)
		}
	}
}
