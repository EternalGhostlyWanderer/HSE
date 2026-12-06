package system_test

import (
	"strings"
	"testing"
	"time"

	"dz3/platform/system"
)

func TestIDGenerator(t *testing.T) {
	ids := system.IDGenerator{}
	first, second := ids.NewID("sub"), ids.NewID("sub")
	if !strings.HasPrefix(first, "sub_") || len(first) != len("sub_")+16 {
		t.Errorf("id %q, ожидался вид sub_ и 16 hex-символов", first)
	}
	if first == second {
		t.Error("два id подряд совпали")
	}
}

func TestClockTruncatesToMicroseconds(t *testing.T) {
	now := system.Clock{}.Now()
	if now.Location() != time.UTC || now.Nanosecond()%1000 != 0 {
		t.Errorf("время %v, ожидалось UTC с точностью до микросекунд", now)
	}
}

func TestGetenv(t *testing.T) {
	t.Setenv("DZ3_TEST_STRING", "value")
	t.Setenv("DZ3_TEST_INT", "42")
	t.Setenv("DZ3_TEST_BAD_INT", "сорок два")
	t.Setenv("DZ3_TEST_DURATION", "15s")
	t.Setenv("DZ3_TEST_EMPTY", "")

	if got := system.Getenv("DZ3_TEST_STRING", "x"); got != "value" {
		t.Errorf("Getenv = %q, ожидалось value", got)
	}
	if got := system.Getenv("DZ3_TEST_EMPTY", "x"); got != "x" {
		t.Errorf("пустая переменная должна давать умолчание, получено %q", got)
	}
	if got := system.GetenvInt("DZ3_TEST_INT", 1); got != 42 {
		t.Errorf("GetenvInt = %d, ожидалось 42", got)
	}
	if got := system.GetenvInt("DZ3_TEST_BAD_INT", 1); got != 1 {
		t.Errorf("нечисловое значение должно давать умолчание, получено %d", got)
	}
	if got := system.GetenvDuration("DZ3_TEST_DURATION", time.Second); got != 15*time.Second {
		t.Errorf("GetenvDuration = %v, ожидалось 15s", got)
	}
	if got := system.GetenvDuration("DZ3_TEST_MISSING", time.Second); got != time.Second {
		t.Errorf("отсутствующая переменная должна давать умолчание, получено %v", got)
	}
}
