//go:build go1.27

package go127

import "testing"

// 三层配置：Config -> DatabaseOpts -> ServerOpts
// 关键：中间层用嵌入（anonymous field），字段才会被“提升”到外层。
type ServerOpts struct {
	Host string
	Port int
}

type DatabaseOpts struct {
	ServerOpts // Host、Port 提升到 DatabaseOpts
	MaxConns   int
}

type Config struct {
	DatabaseOpts // MaxConns、Host、Port 再提升到 Config
	AppName      string
}

// oldStyleConfig 1.26 及以前：必须按层级一层层写字面量。
func oldStyleConfig() Config {
	return Config{
		AppName: "billing",
		DatabaseOpts: DatabaseOpts{
			MaxConns: 32,
			ServerOpts: ServerOpts{
				Host: "db.internal",
				Port: 5432,
			},
		},
	}
}

// flattenedConfig Go 1.27：提升后的字段可以直接写在外层字面量里。
func flattenedConfig() Config {
	return Config{
		AppName:  "billing",
		MaxConns: 32,
		Host:     "db.internal",
		Port:     5432,
	}
}

func TestStructLiteralFlattening(t *testing.T) {
	old := oldStyleConfig()
	flat := flattenedConfig()

	if old != flat {
		t.Fatalf("configs differ:\nold = %+v\nflat = %+v", old, flat)
	}

	t.Logf("1.26 nested = %+v", old)
	t.Logf("1.27 flat   = %+v", flat)
}
