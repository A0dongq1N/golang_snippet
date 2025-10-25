package csvsnippet

import (
	"github.com/olekukonko/tablewriter"
	"os"
	"testing"
)

func TestCsvWriter(t *testing.T) {
	table := tablewriter.NewWriter(
		os.Stdout,
	)

	table.SetHeader([]string{"name", "age", "address"})

	data := [][]string{
		{"qpz", "32", "sz"},
		{"wf", "34", "hb"},
	}

	for _, v := range data {
		table.Append(v)
	}
	table.Render()
}

/*
2025年09月20日16:18:59
tablewriter新旧版本差异巨大，用法完全不同，目前体验下来还是旧版本更符合直觉使用

*/
