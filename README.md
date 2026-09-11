# envtkl

`envtkl` is a command-line tool that loads environment variables from a
[Tickle](https://codeberg.org/yuce/tickle) configuration file (`.env.tkl`) and either:

- runs another command with those variables injected into its environment, or
- prints the variables in a format suitable for other tools (e.g. `docker run`,
  or the classic `KEY=value` form).

It is built on top of [`go-env`](https://codeberg.org/yuce/go-env), which reads
configuration from a [Tickle](https://codeberg.org/yuce/tickle) file (`.env.tkl`)
and falls back to the process environment when the file doesn't define a key.

## Why

Managing per-project secrets and settings via `.env` files is common, but shell
tooling around them is awkward: you need to know whether your `.env` parser
exports, sources, or prefixes things correctly, and formats differ between
tools like Docker Compose, `docker run`, and `env`. `envtkl` gives you a single
place to define your configuration once and consume it from anywhere.

## Configuration files

By default `envtkl` collects key/value pairs from the following sources and
merges them into the child's environment:

1. The current process environment (`os.Environ`).
2. An optional global file `~/.env.global.tkl` in your home directory (skipped
   with `-LocalOnly`).
3. A local `.env.tkl` file in the current working directory.

The `.env.tkl` file uses the [Tickle](https://codeberg.org/yuce/tickle)
configuration format, which is a YAML-like key/value syntax:

```tickle
DATABASE_URL: "postgres://localhost:5432/app"
DEBUG: true
PORT: 8080
```

## Installation

```sh
go install codeberg.org/yuce/envtkl/cmd/envtkl@latest
```

Or build it locally:

```sh
git clone https://codeberg.org/yuce/envtkl
cd envtkl
go build -o build/envtkl ./cmd/envtkl
```

If you have [cake](https://codeberg.org/yuce/cake) installed, you can also run
`cake all` to build using the provided `cake.tkl`.

## Usage

### Run a command with the loaded environment

```sh
envtkl -- python manage.py migrate
```

This launches `python manage.py migrate` with the merged environment: the
current process environment plus every key defined in the `.env.tkl` files. The
child process inherits `stdin`, `stdout`, and `stderr`. If the child exits with
an error, `envtkl` reports it and exits with status `1`.

Make sure you start with the `--` argument, so flags in the command doesn't confuse
`envtkl`.

### Print Docker-compatible arguments

```sh
envtkl -Docker
# -e DATABASE_URL=postgres://localhost:5432/app -e DEBUG=true -e PORT=8080
```

Useful for interpolating into a `docker run` invocation:

```sh
docker run $(envtkl -Docker) myimage
```

### Print `KEY=value` pairs

```sh
envtkl -Env
# DATABASE_URL=postgres://localhost:5432/app DEBUG=true PORT=8080
```

### Nul-separated output

Both `-Docker` and `-Env` accept `-Nul` to emit a NUL byte between entries
instead of a space, which is safe for arbitrary values (including ones that
contain spaces or newlines):

```sh
envtkl -Env -Nul | xargs -0 docker run
```

## Flags

| Flag          | Description                                                            |
| ------------- | ---------------------------------------------------------------------- |
| `-Docker`     | Output Docker-compatible environment parameters (`-e KEY=value`).      |
| `-Env`        | Output `KEY=value` environment parameters.                             |
| `-LocalOnly`  | Do not read the global `~/.env.global.tkl` file.                       |
| `-Nul`        | Emit a NUL character between entries instead of a space.               |
| `-Help`, `-h` | Show usage information.                                                |

Notes:

- `-Docker` and `-Env` are mutually exclusive.
- `-Docker` / `-Env` cannot be combined with a command argument; pick one mode.
- Shortcuts (e.g. `-d`, `-e`, `-l`, `-n`) are available when unambiguous.

## Example workflow

Given `./.env.tkl`:

```tickle
GREETING: "hello"
NAME: "world"
```

```sh
$ envtkl -- sh -c 'echo $GREETING $NAME'
hello world
```

## License

Apache License 2.0 — see [LICENSE](LICENSE).
