//go:build !fancy

package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"text/tabwriter"
)

func printDiff(envs *[]string, diff *map[string]map[string]string) {
	var err error
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	defer func() {
		err := w.Flush()
		if err != nil {
			log.Fatalln("Cannot flush writer", err)
		}
	}()

	headers := fmt.Sprintf("Keys\t%s\n", strings.Join(*envs, "\t"))
	_, err = fmt.Fprint(w, headers)
	if err != nil {
		log.Fatalln("Cannot print header", err)
	}
	for varKey, values := range *diff {
		buffer := ""
		for _, env := range *envs {
			buffer = buffer + "\t" + values[env]
		}
		_, err = fmt.Fprintf(w, "%s%s\n", varKey, buffer)
		if err != nil {
			log.Fatalln("Cannot print table line", err)
		}
	}
}
