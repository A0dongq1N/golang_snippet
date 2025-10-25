package testingsnippet

import (
	"flag"
	"testing"
)

var customStringParam string
var customInt64Param int64

func init() {
	flag.StringVar(&customStringParam, "custom-string-param", "default", "自定义字符串类型参数")
	flag.Int64Var(&customInt64Param, "custom-int64-param", 1024, "自定义整形参数")
}

func TestAdditionalCmdParam(t *testing.T) {
	flag.Parse()
	t.Logf("接收到自定义字符串类型参数:%s", customStringParam)
	t.Logf("接收到自定义字符串类型参数:%d", customInt64Param)

}

/*
运行方式：
go test -v ./cmd_param_test.go -args -custom-string-param=customVal -custom-int64-param=2048
*/

/*
为什么必须加 -args？
go test 会先解析所有以 -test. 开头的标准测试参数（如 -test.run、-test.v 等）。
遇到 -args 后，后面的所有参数才会原封不动地传给测试程序。
不加 -args，-custom-param=myVal 会被 go test 报错为“未知参数”。
*/
