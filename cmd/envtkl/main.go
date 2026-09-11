package main

import (
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"strings"

	"codeberg.org/yuce/go-clif"
	"codeberg.org/yuce/go-env"
)

type Flags struct {
	Docker    bool `env:"Output Docker-compatible environment parameters"`
	Env       bool `env:"Output env-compatible environment parameters"`
	LocalOnly bool `env:"Prevent global ~/.env.global file to b read"`
	Nul       bool `env:"Emit the Nul character between environment entries instead of space"`
}

func makeEnv(m map[string]any) []string {
	res := os.Environ()
	for k, v := range m {
		res = append(res, fmt.Sprintf("%s=%v", k, v))
	}
	return res
}

func run() error {
	var flags Flags
	args, err := clif.Parse(&flags, clif.WithArgMax(math.MaxInt))
	if err != nil {
		if clif.IsEarlyExit(err) {
			return nil
		}
		return err
	}
	if flags.Docker && flags.Env {
		return errors.New("-Docker and -Env flags are mutually exclusive")
	}
	if (flags.Docker || flags.Env) && len(args) > 0 {
		return errors.New("-Docker/-Env flags are not supported when passing arguments")
	}
	m := map[string]any{}
	opts := []env.Option{env.UseEnviron(false)}
	if !flags.LocalOnly {
		opts = append(opts, env.WithDefaultGlobalEnvFile())
	}
	if err := env.Load(m, opts...); err != nil {
		return err
	}
	sep := ' '
	if flags.Nul {
		sep = 0
	}
	if flags.Docker {
		printDocker(m, sep)
		return nil
	}
	if flags.Env {
		printEnv(m, sep)
		return nil
	}
	if len(args) == 0 {
		return errors.New("command or one of -Docker/-Env flag is required")
	}
	return runCmd(args, m)
}

func printDocker(environ map[string]any, sep rune) {
	var sb strings.Builder
	for k, v := range environ {
		sb.WriteString("-e ")
		sb.WriteString(k)
		sb.WriteString("=")
		sb.WriteString(fmt.Sprint(v))
		sb.WriteRune(sep)
	}
	_, _ = os.Stdout.WriteString(sb.String())
}

func printEnv(environ map[string]any, sep rune) {
	var sb strings.Builder
	for k, v := range environ {
		sb.WriteString(k)
		sb.WriteString("=")
		sb.WriteString(fmt.Sprint(v))
		sb.WriteRune(sep)
	}
	_, _ = os.Stdout.WriteString(sb.String())
}

func runCmd(args []string, environ map[string]any) error {
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = makeEnv(environ)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func main() {
	if err := run(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "ERR: %v\n", err)
		os.Exit(1)
	}
}
