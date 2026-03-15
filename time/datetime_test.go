package timesnippet

import (
	"testing"
	"time"
)

func TestDateTime(t *testing.T) {
	now := time.Now()
	dt := NewDateTime(now)
	t.Logf("now: %v", now.String())
	t.Logf("dt: %v", dt.String())

	// 转为 "2006-01-02 15:04:05" 格式
	formatted := dt.Format(TimeFormat)
	t.Logf("dt as string: %s", formatted)

	// 解析 "2006-01-02 15:04:05" 格式为 DateTime
	parsed, err := ParseDateTime(formatted)
	if err != nil {
		t.Fatalf("failed to parse datetime: %v", err)
	}
	t.Logf("parsed: %v", parsed.String())
}
