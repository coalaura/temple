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
temple -f values.json -d environment:production --strict -o .env config.tmpl
```

```dotenv
APP_NAME=store
PORT=8080
ENV=production
```

Missing keys normally render as empty strings. With `--strict`, a missing key stops rendering and leaves any existing output file untouched.

### Working with data

- `--data-file` expects a JSON object. Use [Go template syntax](https://pkg.go.dev/text/template#hdr-Actions) to access nested fields, loop over arrays, or test conditions.
- Each `--data` sets a top-level key to a string. It overrides the JSON value, and if you repeat a key, the last value wins.
- Only the first colon separates the key from the value, so `-d 'url:https://example.com'` works as written.
- For keys containing punctuation, use `{{index . "app-name"}}`.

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
| `-f`, `--data-file` | Load a JSON object from a file. |
| `-d`, `--data` | Set a `key:value` pair. Repeat for multiple keys. |
| `-t`, `--type` | Choose `auto` (default), `text`, or `html`. |
| `-s`, `--strict` | Fail if a referenced key is missing. |
