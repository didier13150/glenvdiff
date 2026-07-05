# GlEnvDiff

Print variables which are different between two or more environments.

Variables are read from a glcli export file.

## Installation

```
go install github.com/didier13150/glenvdiff@latest
```

## Application Usage

```
❯ ./glenvdiff -h
Print variables which are different between two or more env.
Vars are read from glcli export file

Usage: ./glenvdiff [options]
  -exclude value
        Variable to exclude. Can be specified more than one time
  -simple
        Simply print differences (aka: not in a table).
  -strict
        Print only vars with differences.
  -varfile string
        File which contains vars. (default ".gitlab-vars.json")
  -verbose
        Make application more talkative.
```
