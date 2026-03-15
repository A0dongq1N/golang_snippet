package uuid

import (
	"testing"

	"github.com/ash3in/uuidv8"
	"github.com/google/uuid"
)

func TestUUIDV4(t *testing.T) {
	uuid1 := uuid.New().String()
	uuid2 := uuid.New().String()
	t.Logf("uuid1: %v", uuid1)
	t.Logf("uuid2: %v", uuid2)
}

func TestUUIDV7(t *testing.T) {
	uuid1, err := uuid.NewV7()
	if err != nil {
		t.Fatalf("failed to generate uuid: %v", err)
	}
	uuid2, err := uuid.NewV7()
	if err != nil {
		t.Fatalf("failed to generate uuid: %v", err)
	}
	t.Logf("uuid1: %v, len=%d", uuid1, len(uuid1))
	t.Logf("uuid2: %v, len=%d", uuid2, len(uuid2))
}

func TestUUIDV8(t *testing.T) {
	// UUID v8 为实现自定义格式，google/uuid 暂不支持，使用 github.com/ash3in/uuidv8
	uuid1, err := uuidv8.New()
	if err != nil {
		t.Fatalf("failed to generate uuid v8: %v", err)
	}
	uuid2, err := uuidv8.New()
	if err != nil {
		t.Fatalf("failed to generate uuid v8: %v", err)
	}
	t.Logf("uuid1: %v, len=%d", uuid1, len(uuid1))
	t.Logf("uuid2: %v, len=%d", uuid2, len(uuid2))

	// 自定义参数生成（时间戳、时钟序列、节点）
	parsed, err := uuidv8.FromString(uuid1)
	if err != nil {
		t.Fatalf("failed to parse uuid v8: %v", err)
	}
	t.Logf("parsed: timestamp=%d, clockSeq=%d, node=%x", parsed.Timestamp, parsed.ClockSeq, parsed.Node)
}
