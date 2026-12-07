ADR-013 Amendment 5 rev-17: executable T95/T118 comparator corpus

Reference: unmodified v0.22.0, d699713f4316ba2df24614492f873870f30aa58d.
The source was extracted with git archive and built without source edits.
reference.json records the source archive and binary SHA-256, exact build
and CLI commands, and SHA-256 of every archive, mapping and golden. Raw Git
commit/tree/blob proofs authenticate the pinned release and its real
workflow JSON/human serializers and CLI exit behavior offline.

Each .tar.gz is a portable regular-file repository snapshot, including
Git objects, refs, index and local configuration (autocrlf and filemode
false for native cross-platform restoration). No hooks, external Git
directory, symlink, executable helper or live shadow is required. Each
golden was recorded from a separate fresh restoration by the reference
CLI: JSON with --no-write --json --quiet; human with --no-write. The .exit
file records their common actual process exit. cases.json maps each
named case to its repository snapshot, target and optional Git fault.

Tests use the candidate's actual workflow serializers. The only report
normalizations are the agreed one-field release schema lift (1.3 to 1.4),
blanking verified_at, and (U16-97) replacing the expected golden's single
repository.git_version, recorded as "git version 2.55.0", with the exact
trimmed `git --version` output of the Git binary that PATH resolves before
the recording shim is installed; the shim must delegate to that same path.
Candidate bytes are never edited beyond the clock. Human bytes and exits
are compared separately without normalization. Candidate schema 1.4 is
required before lifting the reference. The unicode-ordinary control uses
an actual non-ASCII dependency name and a real release golden, not an
ASCII proxy.

T118 sets the constructor seam to nil before root admission. A3 metadata,
tree listings and captured-path cleanup are forbidden in that arm; the
released shadow lifetime remains in force. A3-only fault variants share
their underlying off repository state because there is no A3 observer
left to fault. These cases are release comparators, not substitutes for
the separate consuming T96-T111 product matrix. In t106-one-member and
t106-two-members the original drift preempts the configured snapshot
fault; a separate ordinary control verifies that fault is really reached.

Seven separate ordinary T118 on/off accounting leaves itemize actual
root/shadow D47 probes (including binding) and the two cleanup commands
per allocation. T95 uses the same seven forward/landed/fail-fast/memo/all
shapes, but preserves D47 in all three arms. Only W capture and the
test-only cleanup/lifetime selection change. Its third arm faults only
dependency-prefix metadata, delegating identity/open/close to the real
native adapter. Successful nested passes stay live until context close;
handles are closed at each W phase. Both parent orders genuinely reuse a
shared child's memoized pass.

The transparent Git recorder is a copy of the running Go test executable
(git.exe on Windows), delegating to installed Git. It records full argv,
cwd and actual temporary patch hashes. It injects only explicitly named
Git command failures. Logs retain raw events. Counter comparisons map
only random shadow/root locations and content-bound temporary patch
names; OIDs, argument boundaries and options remain. D47 command order
is checked separately. Cleanup can legitimately move later with captured
lifetimes, so full command counters, not cleanup's sequence position,
are equal across lifetime arms.

No test reads bin/, fetches a tag, builds a reference binary or uses the
network. .gitattributes prevents line-ending conversion of frozen bytes.
Registration is a5ComparatorLeaves(add) in a5WindowsTable; all 43 terminal
paths belong in the required native table, never an optional section.
