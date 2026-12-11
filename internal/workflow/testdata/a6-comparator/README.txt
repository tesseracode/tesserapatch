ADR-013 Amendment 6 (D65, A6-T49): default-run release comparator

Reference: unmodified v0.23.0, 78c421179f8dc440c0a3c18beb340c55019c1396.
The source was extracted with git archive and built without source edits.
reference.json records the commit, tree, source archive and binary
SHA-256, the exact archive, build and CLI argv, raw Git commit/tree/blob
proofs of the release's schema constants and serializers, and SHA-256 of
every archive, mapping and golden used here.

The corpus is every unique A5 comparator target (the A5 repository
snapshots under ../a5-comparator are reused, with their Git faults) plus
the A6.1 shapes A6-E1, A6-E3, A6-E6 (k = 33) and A6-E9, which are new
portable snapshots here built the same way. Each A6 snapshot is a
regular-file repository with autocrlf and filemode false, no hooks and no
reflogs.

Each .golden holds one block per CLI form, recorded from a separate fresh
restoration by the reference binary:

  $ <argv>
  exit <N>
  stdout <byte length>
  <stdout bytes>
  stderr <byte length>
  <stderr bytes>

Single-feature cases record verify <slug> --no-write --json --quiet,
--no-write, --no-write --quiet and the writing form --json --quiet.
all-* cases record verify --all --no-write --json --quiet, --no-write and
--no-write --quiet. Every form was recorded twice and both recordings
were identical apart from verified_at.

There is no schema lift: default runs of the candidate must emit the
released schema 1.4 and aggregate 1.0 bytes. The only normalizations are
blanking verified_at and replacing the recorded "git version 2.55.0"
with the exact output of the Git binary the test resolves. Human output,
quiet lines and exit codes are compared byte for byte.

No test reads bin/, fetches a tag, builds a reference binary or uses the
network. Do not regenerate these files from a candidate build.
