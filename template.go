package main

import (
	"bytes"
	"fmt"
	htmltemplate "html/template"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	texttemplate "text/template"
	"text/template/parse"
)

type templateOptions struct {
	mode   string
	strict bool
}

func (options templateOptions) index(value any, indexes ...any) (any, error) {
	for _, key := range indexes {
		switch container := value.(type) {
		case map[string]any:
			name, valid := key.(string)
			if !valid {
				return nil, fmt.Errorf("cannot index an object with %T", key)
			}

			var found bool

			value, found = container[name]
			if !found && options.strict {
				return nil, fmt.Errorf("missing key %q", name)
			}
		case []any:
			position, valid := indexPosition(key)
			if !valid || position < 0 || position >= len(container) {
				return nil, fmt.Errorf("invalid array index %v", key)
			}

			value = container[position]
		case string:
			position, valid := indexPosition(key)
			if !valid || position < 0 || position >= len(container) {
				return nil, fmt.Errorf("invalid string index %v", key)
			}

			value = container[position]
		case nil:
			if options.strict {
				return nil, fmt.Errorf("cannot index a missing value")
			}

			return nil, nil
		default:
			return nil, fmt.Errorf("cannot index a value of type %T", value)
		}
	}

	return value, nil
}

func render(writer io.Writer, name string, source []byte, data map[string]any, options templateOptions) error {
	err := executeTemplate(writer, name, source, data, options)
	if err != nil {
		return fmt.Errorf("render template %q: %w", name, err)
	}

	return nil
}

func executeTemplate(writer io.Writer, name string, source []byte, data map[string]any, options templateOptions) error {
	missingKey := "missingkey=default"

	if options.strict {
		missingKey = "missingkey=error"
	}

	functions := texttemplate.FuncMap{
		"index":              options.index,
		"__templeEmptyValue": emptyValue,
	}

	parsed, err := texttemplate.New(filepath.Base(name)).Funcs(functions).Option(missingKey).Parse(string(source))
	if err != nil {
		return err
	}

	templates := parsed.Templates()

	for _, associated := range templates {
		normalizeOutput(associated.Root)
	}

	useHTML := options.mode == "html" || (options.mode == "auto" && isHTML(name, source))
	if !useHTML {
		return parsed.Execute(writer, data)
	}

	html := htmltemplate.New(parsed.Name()).Funcs(htmltemplate.FuncMap(functions)).Option(missingKey)

	for _, associated := range templates {
		_, err = html.AddParseTree(associated.Name(), associated.Tree)
		if err != nil {
			return err
		}
	}

	return html.ExecuteTemplate(writer, parsed.Name(), data)
}

func normalizeOutput(list *parse.ListNode) {
	if list == nil {
		return
	}

	for _, node := range list.Nodes {
		switch node := node.(type) {
		case *parse.ActionNode:
			if len(node.Pipe.Decl) != 0 {
				continue
			}

			// Go requires predefined HTML escapers to remain last in their pipeline.
			lastCommand := node.Pipe.Cmds[len(node.Pipe.Cmds)-1]

			identifier, isIdentifier := lastCommand.Args[0].(*parse.IdentifierNode)
			if isIdentifier && (identifier.Ident == "html" || identifier.Ident == "urlquery") {
				continue
			}

			// Normalize only printed nil values; preserve control flow and literal "<no value>" text.
			command := &parse.CommandNode{
				NodeType: parse.NodeCommand,
				Pos:      node.Pos,
				Args:     []parse.Node{parse.NewIdentifier("__templeEmptyValue").SetPos(node.Pos)},
			}
			node.Pipe.Cmds = append(node.Pipe.Cmds, command)
		case *parse.IfNode:
			normalizeOutput(node.List)
			normalizeOutput(node.ElseList)
		case *parse.RangeNode:
			normalizeOutput(node.List)
			normalizeOutput(node.ElseList)
		case *parse.WithNode:
			normalizeOutput(node.List)
			normalizeOutput(node.ElseList)
		}
	}
}

func emptyValue(value any) any {
	if value == nil {
		return ""
	}

	return value
}

func isHTML(name string, source []byte) bool {
	extension := strings.ToLower(filepath.Ext(name))

	switch extension {
	case ".html", ".htm", ".xhtml":
		return true
	}

	source = bytes.TrimPrefix(source, []byte{0xef, 0xbb, 0xbf})
	return strings.HasPrefix(http.DetectContentType(source), "text/html")
}

func indexPosition(value any) (int, bool) {
	switch value := value.(type) {
	case int:
		return value, true
	case int64:
		position := int(value)
		return position, int64(position) == value
	default:
		return 0, false
	}
}
