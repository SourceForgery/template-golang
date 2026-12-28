# template-golang

Build the CLI with `make build`. Run `make tools` once with the Go binary directory on your PATH, then use `make check` for the same checks as CI.

## Try the example

```sh
bin/template-golang --help
bin/template-golang -vv --log-format=json example
bin/template-golang -v example --delay=10s
```

Press Ctrl+C during the delay to cancel. On Unix, SIGINT exits with 130 and SIGTERM with 143. Usage errors exit with 2 and runtime errors with 1.

Logs go to stderr by default. Repeat `-v` or `-q` to change verbosity. Choose `--log-output` with stderr, stdout or a file path, `--log-format` with console or json, and `--log-color` with auto, always or never. A nonempty NO_COLOR disables color.

## Shell completion

Run the command for your shell after adding the build directory to PATH. For Zsh, initialize completion with `autoload -Uz compinit && compinit` first if needed.

| Shell | Load for this session |
| --- | --- |
| Bash | `source <(template-golang completion bash)` |
| Zsh | `source <(template-golang completion zsh)` |
| Fish | `template-golang completion fish \| source` |

King generates scripts from the Kong command model in `cli.go`. When adapting this template, update the module path, internal imports and appName together.
