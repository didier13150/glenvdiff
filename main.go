package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/didier13150/gllib"
)

type stringSliceFlag []string

func (s *stringSliceFlag) String() string {
	return strings.Join(*s, ", ")
}

func (s *stringSliceFlag) Set(value string) error {
	*s = append(*s, value)
	return nil
}

func main() {

	var excludes stringSliceFlag
	varsFile := ".gitlab-vars.json"
	verboseMode := false
	strictMode := false
	simpleMode := false

	if len(os.Getenv("GLCLI_VAR_FILE")) > 0 {
		varsFile = os.Getenv("GLCLI_VAR_FILE")
	}

	var varsFileOpt = flag.String("varfile", varsFile, "File which contains vars.")
	var verboseOpt = flag.Bool("verbose", false, "Make application more talkative.")
	var strictOpt = flag.Bool("strict", false, "Print only vars with differences.")
	var simpleOpt = flag.Bool("simple", false, "Simply print differences (aka: not in a table).")
	flag.Var(&excludes, "exclude", "Variable to exclude. Can be specified more than one time")

	flag.Usage = func() {
		fmt.Print("Print variables which are different between two or more env.\n")
		fmt.Print("Vars are read from glcli export file\n\n")
		fmt.Printf("Usage: " + os.Args[0] + " [options]\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	var envs = flag.Args()

	if *verboseOpt {
		log.Print("Verbose mode is active")
		verboseMode = true
	}
	if *strictOpt {
		log.Print("Strict mode is active")
		strictMode = true
	}
	if *simpleOpt {
		log.Print("Simple mode is active")
		simpleMode = true
	}
	if varsFileOpt != nil {
		varsFile = *varsFileOpt
	}

	if len(envs) == 0 {
		log.Fatal("Env list cannot be empty")
	} else if len(envs) == 1 {
		log.Fatal("Cannot compare with only one env")
	}

	glvar := gllib.NewGitlabVar("", "", verboseMode)
	if verboseMode {
		log.Printf("Importing variable from %s file\n", varsFile)
	}
	glvar.ImportVars(varsFile)

	varKeys := make(map[string]struct{})
	for _, varItem := range glvar.FileData {
		for _, env := range envs {
			if varItem.Env == env {
				varKeys[varItem.Key] = struct{}{}
			}
		}
	}

	diff := make(map[string]map[string]string)
	for varKey := range varKeys {
		keyWanted := true
		for _, e := range excludes {
			if varKey == e {
				if verboseMode {
					log.Println("Found key which must be excluded: ", e)
				}
				keyWanted = false
			}
		}
		if !keyWanted {
			continue
		}
		refVal := ""
		haveDiff := false
		val := make(map[string]string)
		for _, env := range envs {
			value, inenv := getValue(&glvar, varKey, env)
			key := env
			if inenv != "" && inenv != env {
				key = fmt.Sprintf("%s from %s", env, inenv)
			}
			val[key] = value
			if refVal == "" {
				refVal = value
			} else if refVal != value {
				haveDiff = true
			}
		}
		if !strictMode || haveDiff {
			diff[varKey] = val
		}
	}
	if verboseMode {
		fmt.Print("\n")
	}
	if simpleMode {
		printDiffSimple(&diff)
	} else {
		printDiff(&envs, &diff)
	}
}

func printDiffSimple(diff *map[string]map[string]string) {
	for varKey, values := range *diff {
		for env, value := range values {
			fmt.Printf("%s[%s] = \"%s\"\n", varKey, env, value)
		}
		fmt.Print("\n")
	}
}

func getValue(glvar *gllib.GitlabVar, key string, env string) (string, string) {
	for _, varItem := range glvar.FileData {
		if varItem.Key == key && varItem.Env == env {
			return varItem.Value, env
		}
	}
	for _, varItem := range glvar.FileData {
		if varItem.Key == key && varItem.Env == "*" {
			return varItem.Value, "global"
		}
	}
	return "", ""
}
