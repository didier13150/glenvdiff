//go:build fancy

package main

import (
	"fmt"
	"os"

	"github.com/olekukonko/tablewriter"
)

func printDiff(envs *[]string, diff *map[string]map[string]string) {
	table := tablewriter.NewWriter(os.Stdout)
	var buffer []string
	buffer = append(buffer, "Keys")
	for _, env := range *envs {
		buffer = append(buffer, env)
	}
	table.Header(buffer)

	for varKey, values := range *diff {
		var row []string
		row = append(row, varKey)
		for _, env := range *envs {
			row = append(row, fmt.Sprintf("%s", values[env]))
		}
		table.Append(row)
	}
	table.Render()
}
