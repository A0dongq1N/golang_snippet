//go:build go1.27

package uuid127

import (
	"encoding/json"
	"testing"
	"time"

	"uuid"
)

// TestStdUUIDGenerate Go 1.27 标准库 uuid：生成 v4 / v7。
func TestStdUUIDGenerate(t *testing.T) {
	// 无特殊需求用 New()，当前等价于 NewV4()
	v4 := uuid.New()
	t.Log("New()  =", v4.String())

	v4Explicit := uuid.NewV4()
	t.Log("NewV4()=", v4Explicit.String())

	// 数据库主键、需要时间有序时优先 v7
	v7 := uuid.NewV7()
	t.Log("NewV7()=", v7.String())

	if v4 == v7 {
		t.Fatal("v4 and v7 should not be equal")
	}
}

// TestStdUUIDParse 解析多种字符串格式。
func TestStdUUIDParse(t *testing.T) {
	cases := []string{
		"f81d4fae-7dec-11d0-a765-00a0c91e6bf6",
		"{f81d4fae-7dec-11d0-a765-00a0c91e6bf6}",
		"urn:uuid:f81d4fae-7dec-11d0-a765-00a0c91e6bf6",
		"f81d4fae7dec11d0a76500a0c91e6bf6",
		"F81D4FAE-7DEC-11D0-A765-00A0C91E6BF6", // 大小写不敏感
	}

	for _, s := range cases {
		got, err := uuid.Parse(s)
		if err != nil {
			t.Fatalf("Parse(%q): %v", s, err)
		}
		t.Logf("Parse(%q) -> %s", s, got)
	}

	// 确定会成功时用 MustParse
	fixed := uuid.MustParse("f81d4fae-7dec-11d0-a765-00a0c91e6bf6")
	t.Log("MustParse =", fixed)
}

// TestStdUUIDNilAndMax 特殊常量 UUID。
func TestStdUUIDNilAndMax(t *testing.T) {
	nilID := uuid.Nil()
	maxID := uuid.Max()

	t.Log("Nil() =", nilID)
	t.Log("Max() =", maxID)

	if nilID.Compare(maxID) >= 0 {
		t.Fatalf("Nil should sort before Max: compare=%d", nilID.Compare(maxID))
	}
}

// TestStdUUIDCompare v7 按时间递增，Compare 可用于排序。
func TestStdUUIDCompare(t *testing.T) {
	ids := make([]uuid.UUID, 5)
	for i := range ids {
		ids[i] = uuid.NewV7()
		time.Sleep(time.Millisecond) // 拉开时间戳，便于观察顺序
	}

	for i := 1; i < len(ids); i++ {
		if ids[i-1].Compare(ids[i]) >= 0 {
			t.Fatalf("v7 should sort ascending: %s vs %s",
				ids[i-1], ids[i])
		}
	}

	t.Log("sorted v7 ids:")
	for _, id := range ids {
		t.Log(" ", id)
	}
}

// TestStdUUIDJSON 实现 encoding.TextMarshaler，可直接用于 JSON。
func TestStdUUIDJSON(t *testing.T) {
	type User struct {
		ID   uuid.UUID `json:"id"`
		Name string    `json:"name"`
	}

	u := User{ID: uuid.NewV7(), Name: "alice"}
	b, err := json.Marshal(u)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("marshal:", string(b))

	var decoded User
	if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.ID != u.ID {
		t.Fatalf("round-trip failed: %s vs %s", u.ID, decoded.ID)
	}
	t.Log("unmarshal ok:", decoded.ID)
}

// TestStdUUIDVsThirdParty 与仓库根目录 uuid/（github.com/google/uuid）的对照说明。
func TestStdUUIDVsThirdParty(t *testing.T) {
	// 标准库 uuid（Go 1.27+）          |  github.com/google/uuid
	// import "uuid"                     |  import "github.com/google/uuid"
	// uuid.New() / NewV4() / NewV7()    |  uuid.New() / NewV7()
	// 随机位来自 crypto/rand            |  同样偏安全随机
	// 无 NewV8、无 Parse 以外的扩展 API  |  生态更成熟、功能更多

	t.Log("stdlib uuid sample:", uuid.NewV7().String())
}
