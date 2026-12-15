package recipereceipt

import (
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

type gitReply struct {
	Out  string
	Err  string
	Exit int
}

func gitReplyKey(input string, args ...string) string {
	return strings.Join(args, "\x00") + "\n" + input
}

// Re-execute the test binary as Git instead of using a shell shim, so
// protocol faults and real nonzero child exits also run on Windows.
func serveGitReply() int {
	fail := func(err error) int {
		fmt.Fprintln(os.Stderr, err)
		return 127
	}
	data, err := os.ReadFile("git-replies.json")
	if err != nil {
		return fail(err)
	}
	var replies map[string]gitReply
	if err := json.Unmarshal(data, &replies); err != nil {
		return fail(err)
	}
	if len(os.Args) < 8 {
		return fail(fmt.Errorf("missing Git command"))
	}
	input, err := io.ReadAll(io.LimitReader(os.Stdin, 1024))
	if err != nil {
		return fail(err)
	}
	key := gitReplyKey(string(input), os.Args[7:]...)
	reply, ok := replies[key]
	if !ok {
		return fail(fmt.Errorf("unconfigured Git request %q", key))
	}
	out, err := base64.StdEncoding.DecodeString(reply.Out)
	if err != nil {
		return fail(err)
	}
	if _, err := os.Stdout.Write(out); err != nil {
		return fail(err)
	}
	fmt.Fprint(os.Stderr, reply.Err)
	return reply.Exit
}

func fakeGitRepo(t *testing.T) *Repo {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	binDir := t.TempDir()
	name := "git"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if err := os.WriteFile(filepath.Join(binDir, name), data, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir)
	env, err := childGitEnv(os.Environ())
	if err != nil {
		t.Fatal(err)
	}
	return &Repo{root: t.TempDir(), env: env, objectFormat: "sha1", oidLen: 40}
}

func setGitReplies(t *testing.T, repo *Repo, replies map[string]gitReply) {
	t.Helper()
	// Raw binary tree OIDs must survive JSON without UTF-8 replacement.
	encoded := make(map[string]gitReply, len(replies))
	for key, reply := range replies {
		reply.Out = base64.StdEncoding.EncodeToString([]byte(reply.Out))
		encoded[key] = reply
	}
	data, err := json.Marshal(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo.root, "git-replies.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func batchReply(typ, data string) (string, gitReply) {
	sum := sha1.Sum([]byte(fmt.Sprintf("%s %d\x00%s", typ, len(data), data)))
	oid := hex.EncodeToString(sum[:])
	return oid, gitReply{Out: fmt.Sprintf("%s %s %d\n%s\n", oid, typ, len(data), data)}
}

func TestCorrectionObjectRecheckBudget(t *testing.T) {
	repo := fakeGitRepo(t)
	oid, blob := batchReply("blob", "old")
	batch := gitReplyKey(oid+"\n", "cat-file", "--batch")
	headers := gitReplyKey(oid+"\n", "cat-file", "--batch-check")
	header := oid + " blob 3\n"
	for _, available := range []int64{5, 6, 9} {
		t.Run(fmt.Sprint(available), func(t *testing.T) {
			setGitReplies(t, repo, map[string]gitReply{batch: blob})
			s := repo.ObserveCorrectionObjects()
			b := NewBudget()
			if err := b.Charge(MaxTotalProofBytes - available); err != nil {
				t.Fatal(err)
			}
			_, err := repo.readObject(CodeHistoryUnavailable, oid, "blob", b)
			if available == 5 {
				if ref, ok := AsRefusal(err); !ok || ref.Code != CodeLimitExceeded || b.Used() != MaxTotalProofBytes-5 {
					t.Fatalf("failed reservation: used=%d, err=%v", b.Used(), err)
				}
				setGitReplies(t, repo, map[string]gitReply{headers: {Out: header}})
				if err := s.Recheck(); err != nil {
					t.Fatalf("refused body should only need a header: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if available == 9 {
				if _, err := repo.readObject(CodeHistoryUnavailable, oid, "blob", b); err != nil {
					t.Fatal(err)
				}
			}
			if b.Used() != MaxTotalProofBytes {
				t.Fatalf("expected one recheck reservation, used=%d", b.Used())
			}
			setGitReplies(t, repo, map[string]gitReply{headers: {Out: header}, batch: blob})
			if err := s.Recheck(); err != nil {
				t.Fatalf("recheck at exact cap: %v", err)
			}
		})
	}
}

func TestCorrectionObservationLimit(t *testing.T) {
	repo := fakeGitRepo(t)
	head, base, missing := strings.Repeat("a", 40), strings.Repeat("b", 40), strings.Repeat("c", 40)
	headType := gitReplyKey(head+"\n", "cat-file", "--batch-check")
	replies := map[string]gitReply{
		gitReplyKey("", "rev-parse", "--verify", "--quiet", "HEAD"): {Out: head + "\n"},
		headType: {Out: head + " commit 100\n"},
		gitReplyKey("", "merge-base", "--is-ancestor", base, head): {Exit: 128, Err: "error: Could not read " + missing + "\n"},
		gitReplyKey(missing+"\n", "cat-file", "--batch-check"):     {Out: missing + " missing\n"},
	}
	setGitReplies(t, repo, replies)
	s := repo.ObserveCorrectionObjects()
	for i := range MaxOperations {
		oid := fmt.Sprintf("%040x", i)
		if err := s.observe(oid, oid+" blob 1"); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("HEAD remains independently checked", func(t *testing.T) {
		if got, err := repo.HeadCommit(); err != nil || got != head {
			t.Fatalf("unchanged HEAD at capacity: %s, %v", got, err)
		}
		replies[headType] = gitReply{Out: head + " missing\n"}
		setGitReplies(t, repo, replies)
		_, err := repo.HeadCommit()
		wantExit(t, err, CodeHistoryUnavailable, ExitPolicy)
	})
	t.Run("ancestry confirmation propagates limit", func(t *testing.T) {
		_, err := repo.IsAncestor(base, head)
		wantExit(t, err, CodeLimitExceeded, ExitPolicy)
	})
	if len(s.headers) != MaxOperations || s.changed {
		t.Fatalf("unexpected snapshot: %d observations, changed=%t", len(s.headers), s.changed)
	}
}

func TestGitObjectProtocolFailureClasses(t *testing.T) {
	repo := fakeGitRepo(t)
	oid, blob := batchReply("blob", "old")
	for name, reply := range map[string]gitReply{
		"nonnumeric size":   {Out: oid + " blob nope\n"},
		"negative size":     {Out: oid + " blob -1\n"},
		"leading zero":      {Out: oid + " blob 03\n"},
		"signed size":       {Out: oid + " blob +3\n"},
		"fractional size":   {Out: oid + " blob 3.0\n"},
		"overflowing size":  {Out: oid + " blob 9223372036854775808\n"},
		"unknown type":      {Out: oid + " nonsense 3\n"},
		"empty type":        {Out: oid + "  3\n"},
		"extra field":       {Out: oid + " blob 3 extra\n"},
		"wrong OID":         {Out: strings.Repeat("0", 40) + " blob 3\n"},
		"missing LF":        {Out: oid + " blob 3"},
		"trailing reply":    {Out: oid + " blob 3\nextra\n"},
		"missing plus junk": {Out: oid + " missing\nextra\n"},
		"empty reply":       {},
		"unexplained exit":  {Exit: 19},
		"host IO":           {Err: "fatal: unable to read config: Permission denied\n", Exit: 128},
	} {
		t.Run(name, func(t *testing.T) {
			setGitReplies(t, repo, map[string]gitReply{
				gitReplyKey(oid+"\n", "cat-file", "--batch-check"): reply,
				gitReplyKey(oid+"\n", "cat-file", "--batch"):       reply,
			})
			_, err := repo.objectType(CodeProofUnsupported, oid)
			wantExit(t, err, CodeProofUnsupported, ExitIO)
			_, err = repo.readObject(CodeProofUnsupported, oid, "blob", NewBudget())
			wantExit(t, err, CodeProofUnsupported, ExitIO)
		})
	}
	for _, status := range []int{0, 19} {
		t.Run("structured missing exit "+strconv.Itoa(status), func(t *testing.T) {
			reply := gitReply{Out: oid + " missing\n", Exit: status}
			setGitReplies(t, repo, map[string]gitReply{
				gitReplyKey(oid+"\n", "cat-file", "--batch-check"): reply,
				gitReplyKey(oid+"\n", "cat-file", "--batch"):       reply,
			})
			_, err := repo.objectType(CodeProofUnsupported, oid)
			wantExit(t, err, CodeProofUnsupported, ExitPolicy)
			_, err = repo.readObject(CodeProofUnsupported, oid, "blob", NewBudget())
			wantExit(t, err, CodeProofUnsupported, ExitPolicy)
		})
		t.Run("valid reply exit "+strconv.Itoa(status), func(t *testing.T) {
			blob.Exit = status
			setGitReplies(t, repo, map[string]gitReply{
				gitReplyKey(oid+"\n", "cat-file", "--batch-check"): {Out: oid + " blob 3\n", Exit: status},
				gitReplyKey(oid+"\n", "cat-file", "--batch"):       blob,
			})
			typ, typeErr := repo.objectType(CodeProofUnsupported, oid)
			data, readErr := repo.readObject(CodeProofUnsupported, oid, "blob", NewBudget())
			if status == 0 {
				if typ != "blob" || string(data) != "old" || typeErr != nil || readErr != nil {
					t.Fatalf("valid replies: %q %q %v %v", typ, data, typeErr, readErr)
				}
				return
			}
			for _, err := range []error{typeErr, readErr} {
				wantExit(t, err, CodeProofUnsupported, ExitIO)
				wantChildExit(t, err, status)
			}
		})
		t.Run("truncated content exit "+strconv.Itoa(status), func(t *testing.T) {
			setGitReplies(t, repo, map[string]gitReply{
				gitReplyKey(oid+"\n", "cat-file", "--batch"): {Out: oid + " blob 3\no", Exit: status},
			})
			_, err := repo.readObject(CodeProofUnsupported, oid, "blob", NewBudget())
			wantExit(t, err, CodeProofUnsupported, ExitIO)
			if status != 0 {
				wantChildExit(t, err, status)
			}
		})
	}
}

func wantChildExit(t *testing.T, err error, exit int) {
	t.Helper()
	var cause *exec.ExitError
	if !errors.As(err, &cause) || cause.ExitCode() != exit {
		t.Fatalf("child exit %d was not retained: %v", exit, err)
	}
}

func TestProveRejectsMalformedObjectMetadata(t *testing.T) {
	repo := fakeGitRepo(t)
	blob, _ := batchReply("blob", "old")
	tree, treeReply := batchReply("tree", string(rawTreeBytes(t, rawEnt{"100644", "file", blob})))
	base, commitReply := batchReply("commit", "tree "+tree+"\n\nbase\n")
	for _, size := range []string{"3", "nope"} {
		t.Run(size, func(t *testing.T) {
			setGitReplies(t, repo, map[string]gitReply{
				gitReplyKey(base+"\n", "cat-file", "--batch"):       commitReply,
				gitReplyKey(base+"\n", "cat-file", "--batch-check"): {Out: base + " commit 1\n"},
				gitReplyKey(tree+"\n", "cat-file", "--batch"):       treeReply,
				gitReplyKey(blob+"\n", "cat-file", "--batch-check"): {Out: blob + " blob " + size + "\n"},
			})
			vb, err := repo.ValidateBase(validT(t, w("file", "replacement")), base, base)
			if err != nil {
				t.Fatal(err)
			}
			_, err = vb.Prove()
			if size == "3" {
				if err != nil {
					t.Fatalf("valid overwrite metadata: %v", err)
				}
				return
			}
			if refusal := wantExit(t, err, CodeProofUnsupported, ExitIO); refusal.Op != 1 {
				t.Fatalf("wrong failing operation: %v", err)
			}
		})
	}
}

// TestGitAncestryStderrOverflow pins GH #19 N3: stderr is kept up to
// 4096 bytes, and a diagnostic that overflowed is never classified from
// its retained prefix. Recognized missing-object lines padded past the
// cap hide whatever followed, so the answer is host I/O (exit 1), not
// confirmed missing history (exit 2).
func TestGitAncestryStderrOverflow(t *testing.T) {
	repo := fakeGitRepo(t)
	base, baseReply := batchReply("commit", "tree "+strings.Repeat("1", 40)+"\n\nbase\n")
	head, _ := batchReply("commit", "tree "+strings.Repeat("2", 40)+"\n\nhead\n")
	missing := strings.Repeat("3", 40)
	pad := strings.Repeat("error: Could not read "+missing+"\n", 21) + strings.Repeat("fatal: bad object "+missing+"\n", 47)
	if len(pad) != 4096 {
		t.Fatalf("pad is %d bytes", len(pad))
	}
	for _, command := range []string{"merge-base", "rev-list"} {
		for name, c := range map[string]struct {
			stderr string
			exit   int
		}{
			"mixed, short":                 {"error: Could not read " + missing + "\nfatal: input/output error\n", ExitIO},
			"mixed, after 4096 B":          {pad + "fatal: input/output error\n", ExitIO},
			"unrecognized, padded":         {pad + "fatal: unable to read config: Permission denied\n", ExitIO},
			"recognized missing":           {"error: Could not read " + missing + "\nfatal: bad object " + missing + "\n", ExitPolicy},
			"recognized, exactly 4096 B":   {pad, ExitPolicy},
			"recognized, one byte over":    {pad + "e", ExitIO},
			"recognized, padded past 4096": {pad + "fatal: bad object " + missing + "\n", ExitIO},
		} {
			t.Run(command+"/"+name, func(t *testing.T) {
				replies := map[string]gitReply{
					gitReplyKey(base+"\n", "cat-file", "--batch"):              baseReply,
					gitReplyKey(head+"\n", "cat-file", "--batch-check"):        {Out: head + " commit 1\n"},
					gitReplyKey(missing+"\n", "cat-file", "--batch-check"):     {Out: missing + " missing\n"},
					gitReplyKey("", "merge-base", "--is-ancestor", base, head): {Exit: 128, Err: c.stderr},
				}
				if command == "rev-list" {
					replies[gitReplyKey("", "merge-base", "--is-ancestor", base, head)] = gitReply{Exit: 1}
					replies[gitReplyKey("", "rev-list", "--count", head)] = gitReply{Exit: 128, Err: c.stderr}
				}
				setGitReplies(t, repo, replies)
				err := baseErr(repo, validT(t, w("file", "new")), base, head)
				r := wantExit(t, err, CodeHistoryUnavailable, c.exit)
				if c.exit == ExitIO {
					wantChildExit(t, err, 128)
				}
				if truncated := strings.Contains(r.Detail, "stderr truncated"); truncated != (len(c.stderr) > 4096) {
					t.Fatalf("truncation not reported exactly when stderr overflowed: %v", err)
				}
			})
		}
	}
}

func TestGitAncestryFailureClasses(t *testing.T) {
	repo := fakeGitRepo(t)
	base, baseReply := batchReply("commit", "tree "+strings.Repeat("1", 40)+"\n\nbase\n")
	head, _ := batchReply("commit", "tree "+strings.Repeat("2", 40)+"\n\nhead\n")
	missing := strings.Repeat("3", 40)
	missingErr := "error: Could not read " + missing + "\nfatal: Failed to traverse parents of commit " + head + "\n"
	for _, command := range []string{"merge-base", "rev-list"} {
		for name, c := range map[string]struct {
			reply   gitReply
			missing bool
			policy  bool
		}{
			"unexplained exit":     {reply: gitReply{Exit: 19}},
			"host IO":              {reply: gitReply{Exit: 128, Err: "fatal: unable to read config: Permission denied\n"}},
			"unconfirmed missing":  {reply: gitReply{Exit: 128, Err: missingErr}},
			"confirmed missing":    {reply: gitReply{Exit: 128, Err: missingErr}, missing: true, policy: true},
			"unparseable missing":  {reply: gitReply{Exit: 128, Err: "error: Could not read " + missing + "\nerror: could not parse commit " + missing + "\n"}, missing: true, policy: true},
			"mixed missing and IO": {reply: gitReply{Exit: 128, Err: missingErr + "fatal: input/output error\n"}, missing: true},
		} {
			t.Run(command+"/"+name, func(t *testing.T) {
				replies := map[string]gitReply{
					gitReplyKey(base+"\n", "cat-file", "--batch"):              baseReply,
					gitReplyKey(head+"\n", "cat-file", "--batch-check"):        {Out: head + " commit 1\n"},
					gitReplyKey(missing+"\n", "cat-file", "--batch-check"):     {Out: missing + " commit 1\n"},
					gitReplyKey("", "merge-base", "--is-ancestor", base, head): {Exit: 1},
					gitReplyKey("", "rev-list", "--count", head):               {Out: "1\n"},
				}
				if c.missing {
					replies[gitReplyKey(missing+"\n", "cat-file", "--batch-check")] = gitReply{Out: missing + " missing\n"}
				}
				key := gitReplyKey("", "merge-base", "--is-ancestor", base, head)
				if command == "rev-list" {
					key = gitReplyKey("", "rev-list", "--count", head)
				}
				replies[key] = c.reply
				setGitReplies(t, repo, replies)
				err := baseErr(repo, validT(t, w("file", "new")), base, head)
				if c.policy {
					wantExit(t, err, CodeHistoryUnavailable, ExitPolicy)
				} else {
					wantExit(t, err, CodeHistoryUnavailable, ExitIO)
					wantChildExit(t, err, c.reply.Exit)
				}
			})
		}
	}
	for name, c := range map[string]struct {
		merge gitReply
		walk  gitReply
		code  Code
		exit  int
	}{
		"positive ancestry":   {merge: gitReply{}},
		"negative ancestry":   {merge: gitReply{Exit: 1}, walk: gitReply{Out: "2\n"}, code: CodeBaseUnreachable, exit: ExitPolicy},
		"negative with error": {merge: gitReply{Exit: 1, Err: "fatal: I/O error\n"}, code: CodeHistoryUnavailable, exit: ExitIO},
		"positive garbage":    {merge: gitReply{Out: "garbage\n"}, code: CodeHistoryUnavailable, exit: ExitIO},
		"negative garbage":    {merge: gitReply{Exit: 1, Out: "garbage\n"}, code: CodeHistoryUnavailable, exit: ExitIO},
		"walk garbage":        {merge: gitReply{Exit: 1}, walk: gitReply{Out: "garbage\n"}, code: CodeHistoryUnavailable, exit: ExitIO},
		"walk zero":           {merge: gitReply{Exit: 1}, walk: gitReply{Out: "0\n"}, code: CodeHistoryUnavailable, exit: ExitIO},
		"walk missing LF":     {merge: gitReply{Exit: 1}, walk: gitReply{Out: "1"}, code: CodeHistoryUnavailable, exit: ExitIO},
		"walk extra record":   {merge: gitReply{Exit: 1}, walk: gitReply{Out: "1\n2\n"}, code: CodeHistoryUnavailable, exit: ExitIO},
		"walk output cap":     {merge: gitReply{Exit: 1}, walk: gitReply{Out: strings.Repeat("1", (1<<12)+1)}, code: CodeLimitExceeded, exit: ExitPolicy},
	} {
		t.Run(name, func(t *testing.T) {
			setGitReplies(t, repo, map[string]gitReply{
				gitReplyKey(base+"\n", "cat-file", "--batch"):              baseReply,
				gitReplyKey(head+"\n", "cat-file", "--batch-check"):        {Out: head + " commit 1\n"},
				gitReplyKey("", "merge-base", "--is-ancestor", base, head): c.merge,
				gitReplyKey("", "rev-list", "--count", head):               c.walk,
			})
			err := baseErr(repo, validT(t, w("file", "new")), base, head)
			if c.code == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else {
				wantExit(t, err, c.code, c.exit)
			}
		})
	}
}
