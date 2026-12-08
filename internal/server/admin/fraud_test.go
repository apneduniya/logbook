package admin_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/apneduniya/logbook/internal/server/admin"
)

// fraudRead is one fraud_api_reads row.
type fraudRead struct {
	ID              int64
	Path            string
	PathTruncated   bool
	Params          map[string]string
	ParamsTruncated bool
	Subjects        []uuid.UUID
	Status          int
}

func lastFraudRead(ctx context.Context, t *testing.T, f *fixture) fraudRead {
	t.Helper()
	var r fraudRead
	var params []byte
	if err := f.st.Pool.QueryRow(ctx, `SELECT id, path, path_truncated, params, params_truncated, subjects, status
		FROM fraud_api_reads ORDER BY id DESC LIMIT 1`).Scan(&r.ID, &r.Path, &r.PathTruncated, &params, &r.ParamsTruncated, &r.Subjects, &r.Status); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(params, &r.Params); err != nil {
		t.Fatal(err)
	}
	return r
}

// A Fraud Squad read's audit keeps the parameters the API reads ahead of
// any others, so filler parameters can't push what was searched for out of
// it, and says when anything was cut (oauth-5).
func TestFraudReadAuditKeepsReadParametersFirst(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	ctx := context.Background()
	actor := admin.FraudActor{UserID: f.fiona, AppID: uuid.New(), TokenID: uuid.New()}

	for _, tc := range []struct {
		name      string
		params    map[string]string
		path      string
		wantCut   bool
		wantPath  bool
		mustKeep  []string
		mustCount int
	}{
		{"filler before query", map[string]string{
			"a1": strings.Repeat("x", 1024), "a2": strings.Repeat("x", 1024), "a3": strings.Repeat("x", 1024),
			"a4": strings.Repeat("x", 986), "query": "orpheus@example.com",
		}, "/api/admin/v1/user/search_fuzzy", true, false, []string{"query"}, -1},
		{"a long value", map[string]string{"email": strings.Repeat("e", 2000)}, "/api/admin/v1/user/get_user_by_email", true, false, []string{"email"}, 1},
		{"a long path", map[string]string{"id": "1"}, "/api/admin/v1/" + strings.Repeat("p", 2000), false, true, []string{"id"}, 1},
		{"nothing cut", map[string]string{"id": "1", "extra": "y"}, "/api/admin/v1/user/info", false, false, []string{"id", "extra"}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := f.keys.AuditFraudRead(ctx, actor, nil, admin.ReadRecord{Method: http.MethodPost, Path: tc.path, Params: tc.params}); err != nil {
				t.Fatal(err)
			}
			r := lastFraudRead(ctx, t, f)
			for _, k := range tc.mustKeep {
				if _, ok := r.Params[k]; !ok {
					t.Errorf("parameter %s left out: %v", k, r.Params)
				}
			}
			if tc.mustCount >= 0 && len(r.Params) != tc.mustCount {
				t.Errorf("recorded %d parameters, want %d", len(r.Params), tc.mustCount)
			}
			if r.ParamsTruncated != tc.wantCut || r.PathTruncated != tc.wantPath {
				t.Errorf("params_truncated = %v, path_truncated = %v; want %v, %v", r.ParamsTruncated, r.PathTruncated, tc.wantCut, tc.wantPath)
			}
			if len(r.Path) > 1024 {
				t.Errorf("path of %d bytes recorded", len(r.Path))
			}
		})
	}
}

// A Fraud Squad read writes a fraud_squad.read audit row about each user it
// read, which user/audit_log lists with the other reads about that user
// (oauth-12).
func TestFraudReadsAreInTheUsersAuditLog(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	ctx := context.Background()
	actor := admin.FraudActor{UserID: f.pat, AppID: uuid.New(), TokenID: uuid.New()}
	if err := f.keys.AuditFraudRead(ctx, actor, []uuid.UUID{f.orpheus}, admin.ReadRecord{
		Method: http.MethodGet, Path: "/api/admin/v1/user/info", Params: map[string]string{"id": "x"},
	}); err != nil {
		t.Fatal(err)
	}
	read := lastFraudRead(ctx, t, f)
	if len(read.Subjects) != 1 || read.Subjects[0] != f.orpheus {
		t.Fatalf("fraud_api_reads subjects = %v", read.Subjects)
	}

	out := decode[struct {
		Entries []struct {
			Action string `json:"action"`
			Actor  *struct {
				Username string `json:"username"`
			} `json:"actor"`
			SubjectID string         `json:"subject_id"`
			Data      map[string]any `json:"data"`
		} `json:"entries"`
	}](t, f.expect(t, call{target: "/api/admin/v1/user/audit_log?id=" + strconv.FormatInt(f.orpheusID, 10)}, http.StatusOK))
	found := false
	for _, e := range out.Entries {
		if e.Action != "fraud_squad.read" {
			continue
		}
		found = true
		if e.Actor == nil || e.Actor.Username != "pat" || e.SubjectID != f.orpheus.String() ||
			e.Data["app"] != actor.AppID.String() || e.Data["path"] != "/api/admin/v1/user/info" {
			t.Fatalf("fraud_squad.read entry = %+v", e)
		}
		if id, _ := e.Data["fraud_read"].(json.Number).Int64(); id != read.ID {
			t.Fatalf("entry points to fraud read %v, want %d", e.Data["fraud_read"], read.ID)
		}
	}
	if !found {
		t.Fatalf("user/audit_log has no fraud_squad.read entry: %+v", out.Entries)
	}
}
