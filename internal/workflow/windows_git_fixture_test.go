package workflow

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// Use the same native PATH fixture everywhere: Windows bypasses extensionless
// shell scripts. Keep the plan beside the binary, independent of Git's scrubbed
// environment and of the working directory (which may be a shadow).
type verifyGitPlan struct {
	RealGit, Version     string
	Record               bool
	Fail                 string
	Cached               *bool
	Message              string
	Exit                 int
	Ancestor, Descendant string
	Mutation, Path, Body string
}

func installVerifyGit(t *testing.T, plan verifyGitPlan) *gitWrapper {
	t.Helper()
	real, err := filepath.Abs(mustLookGit(t))
	if err != nil {
		t.Fatal(err)
	}
	plan.RealGit = real
	dir := t.TempDir()
	data, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "verify-plan.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	name := "git"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	in, err := os.Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	out, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0755)
	if err != nil {
		in.Close()
		t.Fatal(err)
	}
	_, err = io.Copy(out, in)
	if err := errors.Join(err, in.Close(), out.Close()); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	if found := mustLookGit(t); !strings.EqualFold(filepath.Clean(found), filepath.Join(dir, name)) {
		t.Fatalf("git fixture bypassed: resolved %q instead of %q", found, filepath.Join(dir, name))
	}
	return &gitWrapper{t: t, logPath: filepath.Join(dir, "calls.log")}
}

func TestVerifyGitFixtureRouting(t *testing.T) {
	t.Setenv("LC_ALL", "C")
	w := installVerifyGit(t, verifyGitPlan{Record: true, Fail: "apply", Cached: new(true), Message: "fixture only", Exit: 137})
	args := []string{"apply", "--cached", "--check", `dir with spaces/a'b.txt`}
	out, err := exec.Command("git", args...).CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 137 || string(out) != "fixture only\n" {
		t.Fatalf("cached failure: %q, %v", out, err)
	}
	if out, err := exec.Command("git", "apply", "-h").CombinedOutput(); !strings.Contains(string(out), "git apply") {
		t.Fatalf("uncached apply did not reach Git: %q, %v", out, err)
	}
	if calls := w.Calls(); len(calls) != 2 || !slices.Equal(calls[0].Args, args) || !slices.Equal(calls[1].Args, []string{"apply", "-h"}) {
		t.Fatalf("unexpected calls: %+v", calls)
	}
}

func init() {
	if name := filepath.Base(os.Args[0]); !strings.EqualFold(name, "git") && !strings.EqualFold(name, "git.exe") {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		panic(err)
	}
	dir := filepath.Dir(exe)
	data, err := os.ReadFile(filepath.Join(dir, "verify-plan.json"))
	if errors.Is(err, os.ErrNotExist) {
		return // Other test-binary Git helpers have their own entry points.
	}
	if err != nil {
		panic(err)
	}
	var plan verifyGitPlan
	if err := json.Unmarshal(data, &plan); err != nil {
		panic(err)
	}
	os.Exit(plan.run(dir, os.Args[1:]))
}

func (p verifyGitPlan) run(dir string, args []string) int {
	call := gitCall{Args: args}
	if p.Record {
		cwd, err := os.Getwd()
		if err != nil {
			panic(err)
		}
		call.Env = map[string]string{"CWD": cwd}
		for _, k := range []string{"GIT_NO_LAZY_FETCH", "LC_ALL", "GIT_INDEX_FILE", "GIT_OPTIONAL_LOCKS"} {
			call.Env[k] = os.Getenv(k)
		}
		f, err := os.OpenFile(filepath.Join(dir, "calls.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			panic(err)
		}
		if err := errors.Join(json.NewEncoder(f).Encode(call), f.Close()); err != nil {
			panic(err)
		}
	}
	if p.Version != "" {
		if slices.Equal(args, []string{"--version"}) {
			fmt.Println(p.Version)
			return 0
		}
		fmt.Fprintln(os.Stderr, "fatal: shim refuses subcommand", args)
		return 128
	}
	match := call.Subcommand() == p.Fail
	if p.Fail == "apply" {
		match = call.Has("apply") && (p.Cached == nil || call.Has("--cached") == *p.Cached)
	}
	if p.Fail != "" && match {
		fmt.Fprintln(os.Stderr, p.Message)
		return p.Exit
	}
	if p.Ancestor != "" && len(args) >= 4 && slices.Equal(args[len(args)-4:],
		[]string{"merge-base", "--is-ancestor", p.Ancestor, p.Descendant}) {
		fmt.Fprintln(os.Stderr, "fatal: simulated object store failure")
		return 128
	}
	if p.Mutation != "" {
		if err := p.mutate(dir, call); err != nil {
			panic(err)
		}
	}
	return overlapHeadMoveRun(p.RealGit, args...)
}

func (p verifyGitPlan) mutate(dir string, call gitCall) error {
	// D47 admission precedes inventory capture and does not advance the clock.
	for _, arg := range call.Args {
		if arg == "--show-scope" || strings.Contains(arg, "refs/replace/") || strings.Contains(filepath.ToSlash(arg), "info/grafts") {
			return nil
		}
	}
	for i := 1; i <= 3; i++ {
		err := os.Mkdir(filepath.Join(dir, fmt.Sprint(i)), 0700)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil || i != 3 {
			return err
		}
		switch p.Mutation {
		case "mkdir":
			return os.MkdirAll(p.Path, 0755)
		case "rewrite":
			return os.WriteFile(p.Path, []byte(p.Body), 0644)
		case "append":
			f, err := os.OpenFile(p.Path, os.O_APPEND|os.O_WRONLY, 0)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(f, "mutated by the PATH wrapper")
			return errors.Join(err, f.Close())
		default:
			return fmt.Errorf("unknown mutation %q", p.Mutation)
		}
	}
	return nil
}
