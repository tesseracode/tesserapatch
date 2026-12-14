package receiptpub

// Failure-injection seams. Every seam is nil in production; production
// code only reads them (source_guard_test.go enforces that no production
// file assigns or takes the address of one), and only tests set them.
//
// A seam that returns an error stops the operation at that point and
// leaves the disk exactly as the operation had made it, modelling a
// crash or a failed system call. Nothing is rolled back.
var (
	// boundaryHook runs after each named crash boundary (see the
	// boundary* constants).
	boundaryHook func(point string) error
	// linkFault, when it returns non-nil, replaces the result of the
	// no-replace link (the link is then not attempted).
	linkFault func() error
	// fsyncFault, when it returns non-nil, replaces an fsync result for
	// the named target (see the sync* constants).
	fsyncFault func(target string) error
	// renameFault, when it returns non-nil, stops a journal publication
	// result for the named phase ("prepared" or "installed").
	renameFault func(phase string) error
	// statfsFault rewrites a filesystem qualification result for the
	// labelled directory ("lane" or "final").
	statfsFault func(label string, info fsInfo, err error) (fsInfo, error)
)

// Crash boundaries, in protocol order.
const (
	boundaryStageCreated         = "stage-created"
	boundaryStageWritten         = "stage-written"
	boundaryStageSynced          = "stage-synced"
	boundaryPreparedTempSynced   = "prepared-temp-synced"
	boundaryPreparedLinked       = "prepared-linked"
	boundaryPreparedRenamed      = "prepared-renamed"
	boundaryPreparedDirSynced    = "prepared-dir-synced"
	boundaryRevalidated          = "revalidated"
	boundaryLinked               = "linked"
	boundaryFinalRechecked       = "final-rechecked"
	boundaryFinalSynced          = "final-synced"
	boundaryFinalDirSynced       = "final-dir-synced"
	boundaryInstalledTempSynced  = "installed-temp-synced"
	boundaryInstalledRenamed     = "installed-renamed"
	boundaryInstalledDirSynced   = "installed-dir-synced"
	boundaryStageRemoved         = "stage-removed"
	boundaryStageRemovalSynced   = "stage-removal-synced"
	boundaryJournalRemoved       = "journal-removed"
	boundaryJournalRemovalSynced = "journal-removal-synced"
	boundaryLaneRemoved          = "lane-removed"
)

// Sync targets.
const (
	syncStage          = "stage"
	syncPreparedTemp   = "prepared-temp"
	syncPreparedDir    = "prepared-dir"
	syncFinal          = "final"
	syncFinalDir       = "final-dir"
	syncInstalledTemp  = "installed-temp"
	syncInstalledDir   = "installed-dir"
	syncTempRemoval    = "temp-removal-dir"
	syncStageRemoval   = "stage-removal-dir"
	syncJournalRemoval = "journal-removal-dir"
	syncLaneParent     = "lane-parent-dir"
	syncNewDir         = "new-dir"
	syncNewDirParent   = "new-dir-parent"
)

func boundary(point string) error {
	if boundaryHook == nil {
		return nil
	}
	return boundaryHook(point)
}
