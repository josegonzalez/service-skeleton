# hello-world

An example server for the `service-skeleton` project.

## Building

```shell
# substitute the version number as desired
go build -ldflags "-X main.Version=0.1.0
```

## Usage

```
USAGE
  hello-world <command> [flags]

COMMANDS
  completion   Print or install the shell completion script
  examples     Show examples for every command
  server       Server command
  version      Return the version of the binary

OPTIONS
  -h, --help      show help for the app or a command
  -v, --version   show the version

Run 'hello-world help <command>' or 'hello-world <command> --help' for more information on a command.
```