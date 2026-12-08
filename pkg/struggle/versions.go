package struggle

import "slices"

// Engine returns the engine of rules version v: Compute for RulesVersion,
// ComputeV1 for RulesVersionV1. ok is false for a version this build can't
// run. A minute is always replayed with the version that computed it.
func Engine(v string) (compute func(Input) Result, ok bool) {
	switch v {
	case RulesVersion:
		return Compute, true
	case RulesVersionV1:
		return ComputeV1, true
	}
	return nil, false
}

// ShippedRulesVersions returns, oldest first, the rules versions that
// released agents compute and sign minutes with. A shipped version's results
// never change (ADR 0010): the server re-checks those minutes with the same
// engine for as long as they exist. So the golden files of each shipped
// version, in pkg/struggle, pkg/replay and pkg/submission, are pinned by
// digest, and -update never rewrites them.
//
// The release commit of the first agent that computes with a version adds
// it here, with the digests of its golden files (docs/deploy.md, step 8). A
// release build whose RulesVersion isn't here fails
// (TestReleaseRulesVersionShipped).
func ShippedRulesVersions() []string {
	return []string{RulesVersionV1, RulesVersionV2}
}

// Shipped reports whether rules version v is one of ShippedRulesVersions.
func Shipped(v string) bool {
	return slices.Contains(ShippedRulesVersions(), v)
}

// RulesVersions returns every rules version this build runs, oldest first:
// the shipped ones and the current one.
func RulesVersions() []string {
	vs := ShippedRulesVersions()
	if !slices.Contains(vs, RulesVersion) {
		vs = append(vs, RulesVersion)
	}
	return vs
}
