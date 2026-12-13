<picture>
	<source media="(prefers-color-scheme: dark)" srcset=".github/banner.svg">
	<source media="(prefers-color-scheme: light)" srcset=".github/banner-light.svg">
	<img alt="temple, with Go template braces forming the columns of a classical temple" src=".github/banner-light.svg">
</picture>

`temple` renders Go templates from the command line. Pass values as `key:value` pairs, load a JSON file, or combine the two.

```sh
printf 'Hello, {{.name}}!\n' | temple -d 'name:Alice Smith'
# Hello, Alice Smith!
```

## Installation

1. Download the binary for your platform from [GitHub Releases](https://github.com/coalaura/temple/releases).
2. Rename it to `temple` (`temple.exe` on Windows).
3. On Linux and macOS, run `chmod +x temple` to make it executable.
4. Move it to a directory on your `PATH`.

## Usage

```text
temple [options] [input file]
```

By default, `temple` reads from standard input and writes to standard output. To render a file, pass its path as an argument or use `--input`.

### Render a configuration file

Start with a template named `config.tmpl`:

```gotemplate
APP_NAME={{.app.name}}
PORT={{.app.port}}
ENV={{.environment}}
```

Save the defaults in `values.json`:

```json
{
	"app": { "name": "store", "port": 8080 },
	"environment": "development"
}
```

Override `environment` for production and write the result to `.env`:

```sh
temple -d:f values.json -d environment:production --strict -o .env config.tmpl
```

```dotenv
APP_NAME=store
PORT=8080
ENV=production
```

Missing keys normally render as empty strings. With `--strict`, a missing key stops rendering and leaves any existing output file untouched.

### Working with data

- `--data:file` (`-d:f`) loads a JSON object. Use [Go template syntax](https://pkg.go.dev/text/template#hdr-Actions) to access nested fields, loop over arrays, or test conditions.
- `--data` (`-d`) sets a top-level key to a literal string. Use `--data:number` (`-d:n`), `--data:bool` (`-d:b`), or `--data:json` (`-d:j`) for typed values.
- All data flags are repeatable and apply in command-line order, including files. Later values replace earlier values at the top level; objects are not deep-merged.
- Assignments split at the first colon, so `-d 'url:https://example.com'` works as written. File flags take a path instead of a `key:value` pair.
- Numbers use JSON syntax: `42` becomes a signed 64-bit integer; `42.0`, `0.75`, and `1e3` become 64-bit floats. This also applies to numbers inside JSON values and files. Invalid or out-of-range numbers fail instead of falling back to another type.
- Booleans accept only `true` or `false`. JSON values can be objects, arrays, strings, numbers, booleans, or `null`.
- For keys containing punctuation, use `{{index . "app-name"}}`.

```sh
temple -d:f defaults.json -d:f production.json \
	-d 'name:Alice' -d:n 'retries:3' -d:n 'ratio:0.75' \
	-d:b 'enabled:false' -d:j 'tags:["api","public"]' config.tmpl
```

`--data:file` / `-d:f` replaces the former `--data-file` / `-f` option.

### Rendering HTML

In `auto` mode, `temple` uses Go's [html/template](https://pkg.go.dev/html/template) for `.html`, `.htm`, and `.xhtml` input files or when it detects HTML in the input. Otherwise, it renders plain text.

Use `--type html` for HTML fragments to ensure values are escaped correctly:

```sh
printf '<span>{{.name}}</span>\n' | temple --type html -d 'name:Ben & Jo'
# <span>Ben &amp; Jo</span>
```

## Options

| Flag | Description |
| --- | --- |
| `-i`, `--input` | Read the template from a file (default: `-` for stdin). |
| `-o`, `--output` | Write the result to a file (default: `-` for stdout). |
| `-d`, `--data` | Set a string with `key:value` (repeatable). |
| `-d:n`, `--data:number` | Set an integer or float with `key:number` (repeatable). |
| `-d:b`, `--data:bool` | Set a boolean with `key:true` or `key:false` (repeatable). |
| `-d:j`, `--data:json` | Set any JSON value with `key:json` (repeatable). |
| `-d:f`, `--data:file` | Load a JSON object from a file (repeatable). |
| `-t`, `--type` | Choose `auto` (default), `text`, or `html`. |
| `-s`, `--strict` | Fail if a referenced key is missing. |
