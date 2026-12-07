package workflow

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The test executable doubles as a Git wrapper that moves refs/heads/main
// once, right after the first diff-index (the overlap compare), for D21
// head-moved fixtures. It replaces a #!/bin/sh shim that Windows cannot
// execute, with no shell, helper build or GOOS branch.
func init() {
	name := filepath.Base(os.Args[0])
	realGit := os.Getenv("TPATCH_HEADMOVE_REAL_GIT")
	if (name != "git" && name != "git.exe") || realGit == "" {
		return
	}
	rc := overlapHeadMoveRun(realGit, os.Args[1:]...)
	if slices.Contains(os.Args[1:], "diff-index") {
		if f, err := os.OpenFile(os.Getenv("TPATCH_HEADMOVE_DONE"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600); err == nil {
			f.Close()
			if c := overlapHeadMoveRun(realGit, "-C", os.Getenv("TPATCH_HEADMOVE_ROOT"), "update-ref", "refs/heads/main", os.Getenv("TPATCH_HEADMOVE_TO")); c != 0 {
				fmt.Fprintln(os.Stderr, "headmove shim: update-ref failed")
				os.Exit(125)
			}
		}
	}
	os.Exit(rc)
}

func overlapHeadMoveRun(realGit string, args ...string) int {
	cmd := exec.Command(realGit, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return exit.ExitCode()
		}
		fmt.Fprintln(os.Stderr, err)
		return 125
	}
	return 0
}

// overlapHeadMoveShim puts the wrapper first on PATH: after the first
// diff-index run under it, refs/heads/main in root moves to moved. It
// returns the marker path that exists once the move happened.
func overlapHeadMoveShim(t *testing.T, root, moved string) string {
	t.Helper()
	realGit, err := filepath.Abs(mustLookGit(t))
	if err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	name := "git"
	if strings.EqualFold(filepath.Ext(exe), ".exe") {
		name += ".exe"
	}
	in, err := os.Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	out, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o755)
	if err != nil {
		in.Close()
		t.Fatal(err)
	}
	_, err = io.Copy(out, in)
	if err := errors.Join(err, in.Close(), out.Close()); err != nil {
		t.Fatal(err)
	}
	done := filepath.Join(t.TempDir(), "done")
	t.Setenv("TPATCH_HEADMOVE_REAL_GIT", realGit)
	t.Setenv("TPATCH_HEADMOVE_DONE", done)
	t.Setenv("TPATCH_HEADMOVE_ROOT", root)
	t.Setenv("TPATCH_HEADMOVE_TO", moved)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return done
}
