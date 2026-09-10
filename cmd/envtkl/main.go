package main

import (
	"errors"
	"fmt"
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
	args, err := clif.Parse(&flags)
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
	if flags.Docker {
		printDocker(m)
		return nil
	}
	if flags.Env {
		printEnv(m)
		return nil
	}
	if len(args) < 2 {
		return errors.New("command or one of -Docker/-Env flag is required")
	}
	return runCmd(os.Args[1:], m)
}

func printDocker(environ map[string]any) {
	var sb strings.Builder
	for k, v := range environ {
		sb.WriteString("-e ")
		sb.WriteString(fmt.Sprintf("%q", k))
		sb.WriteString("=")
		switch v.(type) {
		case string, fmt.Stringer:
			sb.WriteString(fmt.Sprintf("%q", v))
		default:
			sb.WriteString(fmt.Sprint(v))
		}
		sb.WriteString(" ")
	}
	fmt.Println(sb.String())
}

func printEnv(environ map[string]any) {
	var sb strings.Builder
	for k, v := range environ {
		sb.WriteString(fmt.Sprintf("%q", k))
		sb.WriteString("=")
		switch v.(type) {
		case string, fmt.Stringer:
			sb.WriteString(fmt.Sprintf("%q", v))
		default:
			sb.WriteString(fmt.Sprint(v))
		}
		sb.WriteString(" ")
	}
	fmt.Println(sb.String())
}

func runCmd(args []string, environ map[string]any) error {
	cmd := exec.Command(args[1], args[2:]...)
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
