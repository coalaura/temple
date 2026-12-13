package main

import (
	"strings"

	"github.com/urfave/cli/v3"
)

type dataFlag struct {
	cli.StringFlag
	entries *[]dataEntry
}

func (flag *dataFlag) PreParse() error {
	if flag.Name == "data" {
		*flag.entries = nil
	}

	return flag.StringFlag.PreParse()
}

func (flag *dataFlag) Set(name, value string) error {
	err := flag.StringFlag.Set(name, value)
	if err != nil {
		return err
	}

	// Capture assignments during parsing; flag actions run in declaration order.
	*flag.entries = append(*flag.entries, dataEntry{kind: flag.Name, value: value})

	return nil
}

func (flag *dataFlag) String() string {
	// The CLI library otherwise displays multi-character aliases with two dashes.
	return strings.Replace(flag.StringFlag.String(), " --d:", " -d:", 1)
}

func newDataFlag(name, alias, usage string, entries *[]dataEntry) *dataFlag {
	return &dataFlag{
		Name:        name,
		Aliases:     []string{alias},
		Usage:       usage,
		HideDefault: true,
		TakesFile:   name == "data:file",
		entries:     entries,
	}
}
