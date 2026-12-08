package submission

import (
	"cmp"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/apneduniya/logbook/pkg/struggle"
)

// TestRowsGolden pins, for every rules version, the minutes the fixture's
// agent computes and signs with it (testdata/rows_<version>.golden): the
// frozen rows a submission of them holds, which the re-check replays with
// the same version. The golden of a shipped version is what agents released
// with it compute, so -update never rewrites it and
// TestShippedRowsGoldensUnchanged pins it.
//
// The packet goldens aren't frozen: they pin the review packet's format,
// which may change for every version, while the rules' results under them
// are pinned here.
func TestRowsGolden(t *testing.T) {
	for _, rules := range struggle.RulesVersions() {
		t.Run(rules, func(t *testing.T) {
			f := buildFixture(t, rules, false)
			rows := slices.Concat(f.frozen, f.lib)
			slices.SortFunc(rows, func(a, b Minute) int {
				return cmp.Or(a.Minute.Compare(b.Minute), cmp.Compare(a.Project, b.Project))
			})
			var b strings.Builder
			for _, r := range rows {
				fmt.Fprintf(&b, "%s %-3s %-5s %2d cuts=%s flags=%s\n", r.Minute.Format("15:04"), r.Project, r.Label, r.Credited,
					codeList(r.Cuts), codeList(r.Flags))
			}
			path := rowsGolden(rules)
			frozen := struggle.Shipped(rules)
			if *update && !frozen {
				if err := os.WriteFile(path, []byte(b.String()), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if b.String() != string(want) {
				hint := "run go test ./pkg/submission -update and review the diff"
				if frozen {
					hint = "rules " + rules + " has shipped, so the minutes it computes must not change"
				}
				t.Fatalf("%s differs (%s):\n%s", path, hint, b.String())
			}
		})
	}
}

// shippedRowsDigests pins testdata/rows_<version>.golden of every shipped
// rules version by its SHA-256 (sha256sum). Never change an entry, or the
// file it pins; the release commit that ships a version adds its entry.
//   - v1: what agent v0.2.0's code (tag v0.2.0) computes on the fixture.
//   - v2: what agent v0.3.0's code computes on the fixture.
var shippedRowsDigests = map[string]string{
	struggle.RulesVersionV1: "9c066ddcfd5b3fd412ac1f4330076a1f2bd601d09aa7b3f7ba5701e881404297",
	struggle.RulesVersionV2: "aa6be061c9b23bc544a11f4862706b9ef640249efc3035b6de495d6381502484",
}

// TestShippedRowsGoldensUnchanged checks the rows golden of every shipped
// rules version against its digest. A shipped version without a digest
// fails, and so does a digest of a version that hasn't shipped.
func TestShippedRowsGoldensUnchanged(t *testing.T) {
	for _, v := range struggle.ShippedRulesVersions() {
		want, ok := shippedRowsDigests[v]
		if !ok {
			t.Errorf("rules %s has shipped, but %s has no digest in shippedRowsDigests", v, rowsGolden(v))
			continue
		}
		b, err := os.ReadFile(rowsGolden(v))
		if err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprintf("%x", sha256.Sum256(b)); got != want {
			t.Errorf("%s changed (digest %s): rules %s has shipped, so the minutes it computes must stay as they are",
				rowsGolden(v), got, v)
		}
	}
	for v := range shippedRowsDigests {
		if !struggle.Shipped(v) {
			t.Errorf("%s has a digest, but rules %s isn't in struggle.ShippedRulesVersions", rowsGolden(v), v)
		}
	}
}

// rowsGolden is the rows golden of a rules version.
func rowsGolden(rules string) string {
	return filepath.Join("testdata", "rows_"+rules+".golden")
}

// codeList lists cut or flag codes, "-" for none.
func codeList(list []string) string {
	if len(list) == 0 {
		return "-"
	}
	return strings.Join(list, ",")
}
