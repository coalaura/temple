package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"

	"github.com/urfave/cli/v3"
)

const commandDescription = `Data is available as {{.key}}. JSON files must contain an object;
all data flags apply in order, replacing matching top-level keys.
Use --data for strings, --data:number for numbers, --data:bool for booleans,
--data:json for JSON values, and --data:file to load a JSON object.
Missing keys render as empty unless --strict is enabled.
Use {{index . "app-name"}} for keys containing punctuation.

Examples:
	temple input.templ -o example.txt -d key:value -d key2:value2
	temple -i greeting.templ -d 'name:Alice Smith'
	temple fragment.templ --type html -d name:Alice
	temple config.templ -d:f values.json -d environment:production -d:n port:8080 --strict
	temple < input.templ > output.txt
	temple -i - -o - -d name:Alice < input.templ`

var Version = "dev"

func main() {
	command := newCommand()

	err := command.Run(context.Background(), os.Args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func newCommand() *cli.Command {
	var entries []dataEntry

	return &cli.Command{
		Name:                      "temple",
		Usage:                     "Render a Go template with JSON or key:value data",
		Description:               commandDescription,
		ArgsUsage:                 "[input file]",
		Version:                   Version,
		DisableSliceFlagSeparator: true,
		Action: func(_ context.Context, command *cli.Command) error {
			return run(command, entries)
		},
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "input",
				Aliases: []string{"i"},
				Usage:   "input file ('-' for stdin)",
				Value:   "-",
			},
			&cli.StringFlag{
				Name:    "output",
				Aliases: []string{"o"},
				Usage:   "output file ('-' for stdout)",
				Value:   "-",
			},
			newDataFlag("data", "d", "string 'key:value' (repeatable)", &entries),
			newDataFlag("data:number", "d:n", "number 'key:value' (repeatable)", &entries),
			newDataFlag("data:bool", "d:b", "boolean 'key:true' or 'key:false' (repeatable)", &entries),
			newDataFlag("data:json", "d:j", "JSON value 'key:json' (repeatable)", &entries),
			newDataFlag("data:file", "d:f", "JSON object file (repeatable)", &entries),
			&cli.StringFlag{
				Name:    "type",
				Aliases: []string{"t"},
				Usage:   "template type: auto, text, or html",
				Value:   "auto",
			},
			&cli.BoolFlag{
				Name:    "strict",
				Aliases: []string{"s"},
				Usage:   "fail when a referenced data key is missing",
			},
		},
	}
}

func run(command *cli.Command, entries []dataEntry) error {
	if command.NArg() > 1 {
		return fmt.Errorf("expected at most one input file")
	}

	input := command.String("input")

	if command.NArg() == 1 {
		if command.IsSet("input") {
			return fmt.Errorf("specify the input file either as an argument or with --input")
		}

		input = command.Args().First()
	}

	options := templateOptions{
		mode:   command.String("type"),
		strict: command.Bool("strict"),
	}

	switch options.mode {
	case "auto", "text", "html":
	default:
		return fmt.Errorf("invalid template type %q: expected auto, text, or html", options.mode)
	}

	data, err := loadData(entries)
	if err != nil {
		return err
	}

	var source []byte

	if input == "-" {
		source, err = io.ReadAll(command.Reader)
	} else {
		source, err = os.ReadFile(input)
	}

	if err != nil {
		return fmt.Errorf("read input %q: %w", input, err)
	}

	var rendered bytes.Buffer

	err = render(&rendered, input, source, data, options)
	if err != nil {
		return err
	}

	output := command.String("output")
	if output == "-" {
		_, err = rendered.WriteTo(command.Writer)
	} else {
		err = writeOutput(output, rendered.Bytes())
	}

	if err != nil {
		return fmt.Errorf("write output %q: %w", output, err)
	}

	return nil
}
