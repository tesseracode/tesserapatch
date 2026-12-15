package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/tesseracode/tesserapatch/internal/bindingcorrect"
	"github.com/tesseracode/tesserapatch/internal/store"
	"github.com/tesseracode/tesserapatch/internal/workflow"
)

// featureCorrections is one feature's status annotation.
type featureCorrections = bindingcorrect.FeatureCorrections

func featureSlugs(features []store.FeatureStatus) []string {
	slugs := make([]string, len(features))
	for i, f := range features {
		slugs[i] = f.Slug
	}
	return slugs
}

// readCorrections is the binding-only correction read shared by
// status, status --dag, doctor and feature deps show (ADR-053 C3). It
// is informational only: no verdict, check, severity, label, lifecycle,
// ordering or exit code depends on it (C3-1). It writes nothing, takes
// no lock and reruns no proof (C3-3). Without a nonempty correction
// slot directory it returns an empty readout after a bounded existence
// check and recheck per feature, and every caller then emits exactly
// what it emitted before (C3-7).
func readCorrections(s *store.Store, slugs []string, dependents bool) bindingcorrect.Readout {
	return bindingcorrect.ReadCorrections(bindingcorrect.ReadOptions{Path: s.Root, Features: slugs, Dependents: dependents})
}

// featureDirNames lists every name under .tpatch/features for doctor,
// so a feature whose status.json is unreadable is still annotated. A
// listing failure yields no names: doctor's own checks report it and
// the annotation never adds an error (C3-1).
func featureDirNames(s *store.Store) []string {
	entries, err := os.ReadDir(filepath.Join(s.Root, ".tpatch", "features"))
	if err != nil {
		return nil
	}
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.Name()
	}
	return names
}

// writeCorrectionsBlock writes the status and status --dag text block.
func writeCorrectionsBlock(w io.Writer, r bindingcorrect.Readout) {
	if r.Empty() {
		return
	}
	fmt.Fprintln(w, "Binding corrections (bindings rechecked; recorded proof not rechecked):")
	r.WriteText(w, "  ")
}

// doctorCorrectionsRan reports whether doctor ran D2, the check whose
// raw manifest validation the correction diagnostics accompany.
func doctorCorrectionsRan(report workflow.DoctorReport) bool {
	for _, c := range report.Checks {
		if c.CheckID == "D2" {
			return true
		}
	}
	return false
}

// writeDoctorCorrectionsJSON writes the unchanged doctor JSON report
// and, only when a correction slot exists, appends one
// binding_corrections member after the report's own members.
func writeDoctorCorrectionsJSON(w io.Writer, report workflow.DoctorReport, r bindingcorrect.Readout) error {
	if r.Empty() {
		return workflow.WriteDoctorJSON(w, report)
	}
	var buf bytes.Buffer
	if err := workflow.WriteDoctorJSON(&buf, report); err != nil {
		return err
	}
	body := bytes.TrimSuffix(buf.Bytes(), []byte("\n}\n"))
	if len(body) == buf.Len() {
		return fmt.Errorf("doctor: unexpected JSON report shape")
	}
	extra, err := json.MarshalIndent(r.Features, "  ", "  ")
	if err != nil {
		return err
	}
	body = append(body, ",\n  \"binding_corrections\": "...)
	body = append(body, extra...)
	body = append(body, "\n}\n"...)
	_, err = w.Write(body)
	return err
}

// writeDoctorCorrectionsHuman writes doctor's informational D2
// correction block after the unchanged human report.
func writeDoctorCorrectionsHuman(w io.Writer, r bindingcorrect.Readout) {
	if r.Empty() {
		return
	}
	fmt.Fprintln(w, "D2 binding corrections (informational; no finding, severity or exit code):")
	r.WriteText(w, "  ")
}
