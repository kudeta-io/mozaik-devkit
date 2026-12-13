package tenant

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

// tenantFake runs the durable steps in memory: each started operation runs for `runs`
// reads, then ends as `ends[kind]` (SUCCEEDED by default).
type tenantFake struct {
	fake
	review   Review
	active   string
	history  []Operation
	starts   []string // kind and proof of every start
	requests map[string]string
	runs     int
	ends     map[string]string
	results  map[string]string
	lostOnce map[string]bool // the first start of this kind loses its answer
	reads    map[string]int
}

func newTenant(active string) *tenantFake {
	f := &tenantFake{active: active, requests: map[string]string{}, ends: map[string]string{},
		results:  map[string]string{"PREPARE_RUNTIME": `{"publicationReady":true}`, "PUBLISH": `{"followUpState":"SUCCEEDED"}`},
		lostOnce: map[string]bool{}, reads: map[string]int{}}
	f.review.Snapshot = Entry{Configuration: Configuration{ID: "new", VersionLabel: "2.0.0", PackageContentHash: "h"},
		Revision: "4", ActiveConfigurationID: active}
	f.review.Validation.Valid, f.review.Plan.ActivationAllowed = true, true
	return f
}

func (f *tenantFake) Review(string) (Review, error) {
	f.review.Snapshot.ActiveConfigurationID = f.active
	return f.review, nil
}
func (f *tenantFake) Seed(string, bool) (SeedResult, error) { return SeedResult{}, nil }

func (f *tenantFake) Snapshot(string) (Entry, error) {
	return Entry{Configuration: f.review.Snapshot.Configuration, ActiveConfigurationID: f.active}, nil
}
func (f *tenantFake) Operations(string) ([]Operation, error) { return f.history, nil }
func (f *tenantFake) StartOperation(id, request, kind string, p Proof) (Operation, error) {
	if known, ok := f.requests[request]; ok {
		for _, o := range f.history {
			if o.ID == known {
				return o, nil // replayed
			}
		}
	}
	restore := ""
	if p.Restoration {
		restore = " restoration"
	}
	f.starts = append(f.starts, kind+" "+p.Revision.String()+" "+p.PackageHash+" "+value(p.ExpectedActive)+restore)
	o := Operation{ID: kind + "-" + request[:8], Kind: kind, State: "QUEUED", Revision: p.Revision,
		PackageHash: p.PackageHash, ExpectedActiveConfigurationID: p.ExpectedActive}
	f.history = append(f.history, o)
	f.requests[request] = o.ID
	if f.lostOnce[kind] {
		f.lostOnce[kind] = false
		return Operation{}, errors.New("connection reset")
	}
	return o, nil
}
func (f *tenantFake) Operation(_, id string) (Operation, error) {
	for i := range f.history {
		o := &f.history[i]
		if o.ID != id {
			continue
		}
		if f.reads[id]++; f.reads[id] > f.runs && (o.State == "QUEUED" || o.State == "RUNNING") {
			o.State = "SUCCEEDED"
			if end := f.ends[o.Kind]; end != "" {
				o.State = end
			}
			o.Result = json.RawMessage(f.results[o.Kind])
			if o.Kind == "PUBLISH" && o.State == "SUCCEEDED" {
				f.active = "new"
			}
		} else if o.State == "QUEUED" {
			o.State = "RUNNING"
		}
		return *o, nil
	}
	return Operation{}, fail("no operation %s", id)
}

func init() { PollEvery = time.Millisecond }

func yes(Review) error { return nil }

func TestActivateRunsTheThreeStepsBoundToTheReview(t *testing.T) {
	f := newTenant("old")
	f.runs = 2
	var progress []string
	r, err := Activate(f, "new", yes, func(s string) { progress = append(progress, s) })
	if err != nil || r.String("state") != "ACTIVATED" || f.active != "new" {
		t.Fatal(r, err)
	}
	want := []string{"PREPARE_RELEASE 4 h old", "PREPARE_RUNTIME 4 h old", "PUBLISH 4 h old"}
	if strings.Join(f.starts, ",") != strings.Join(want, ",") {
		t.Fatal(f.starts)
	}
	if !strings.Contains(strings.Join(progress, "\n"), "PUBLISH: RUNNING") {
		t.Fatal(progress)
	}
}

func TestAVersionActiveBeforeIsRestoredFromItsKeptPreparation(t *testing.T) {
	f := newTenant("old")
	f.review.Snapshot.Configuration.ActivatedAt = "2026-12-08T20:46:42Z"
	f.review.PreparedPublication = true
	// Its first activation replaced the same version with the same proof: that PUBLISH is
	// history, not this restoration.
	old := "old"
	f.history = []Operation{{ID: "first", Kind: "PUBLISH", State: "SUCCEEDED", Revision: "4", PackageHash: "h",
		ExpectedActiveConfigurationID: &old, Result: json.RawMessage(`{"followUpState":"SUCCEEDED"}`)}}
	r, err := Activate(f, "new", yes, nil)
	if err != nil || r.String("state") != "ACTIVATED" || f.active != "new" {
		t.Fatal(r, err)
	}
	if strings.Join(f.starts, ",") != "PUBLISH 4 h old restoration" {
		t.Fatal(f.starts)
	}
	if v, _ := r.Get("restored"); v != true {
		t.Fatal(r)
	}
}

func TestAVersionActiveBeforeWithoutAKeptPreparationIsRefused(t *testing.T) {
	f := newTenant("old")
	f.review.Snapshot.Configuration.ActivatedAt = "2026-12-08T20:46:42Z"
	if _, err := Activate(f, "new", yes, nil); err == nil || !strings.Contains(err.Error(), "push it again as a new version") || len(f.starts) != 0 {
		t.Fatal(err, f.starts)
	}
}

func TestWithoutAnActiveVersionTheProofSaysSo(t *testing.T) {
	f := newTenant("")
	if _, err := Activate(f, "new", yes, nil); err != nil || f.starts[0] != "PREPARE_RELEASE 4 h " {
		t.Fatal(err, f.starts)
	}
}

func TestActivateRefusesBlockedVersionsAndUnconfirmedOnes(t *testing.T) {
	f := newTenant("old")
	f.review.Plan.ActivationAllowed = false
	f.review.Plan.BlockingIssues = []PlanIssue{{Code: "secrets.missing", Message: "Secret x is not set"}}
	_, err := Activate(f, "new", func(Review) error { t.Fatal("no question for a blocked version"); return nil }, nil)
	if err == nil || !strings.Contains(err.Error(), "secrets.missing") || len(f.starts) != 0 {
		t.Fatal(err, f.starts)
	}
	f = newTenant("old")
	if _, err := Activate(f, "new", func(Review) error { return errors.New("not activated") }, nil); err == nil || len(f.starts) != 0 {
		t.Fatal(err, f.starts)
	}
}

func TestAnActiveVersionIsNotActivatedAgain(t *testing.T) {
	f := newTenant("new")
	r, err := Activate(f, "new", func(Review) error { t.Fatal("no question"); return nil }, nil)
	if err != nil || r.String("state") != "ALREADY_ACTIVE" || len(f.starts) != 0 {
		t.Fatal(r, err)
	}
}

func TestALostStartIsReplayedNotDuplicated(t *testing.T) {
	f := newTenant("old")
	f.lostOnce["PUBLISH"] = true
	if _, err := Activate(f, "new", yes, nil); err != nil || len(f.starts) != 3 || f.active != "new" {
		t.Fatal(err, f.starts)
	}
}

func TestAStoppedStepReportsItsBlockersAndARunResumes(t *testing.T) {
	f := newTenant("old")
	f.ends["PREPARE_RUNTIME"] = "BLOCKED"
	f.results["PREPARE_RUNTIME"] = `{"runtimeBlockers":[{"code":"DIRECTORY_IDENTITY_NOT_PROVISIONED","path":"users/alex"}]}`
	_, err := Activate(f, "new", yes, nil)
	if err == nil || !strings.Contains(err.Error(), "DIRECTORY_IDENTITY_NOT_PROVISIONED users/alex") || f.active != "old" {
		t.Fatal(err)
	}
	// Fixed on the tenant: the next run skips the finished release step and retries the runtime.
	f.ends["PREPARE_RUNTIME"] = ""
	f.results["PREPARE_RUNTIME"] = `{"publicationReady":true}`
	if _, err := Activate(f, "new", yes, nil); err != nil || f.active != "new" {
		t.Fatal(err)
	}
	if got := strings.Join(f.starts, ","); got != "PREPARE_RELEASE 4 h old,PREPARE_RUNTIME 4 h old,PREPARE_RUNTIME 4 h old,PUBLISH 4 h old" {
		t.Fatal(got)
	}
}

func TestAPublicationRefusedForAStaleBasisPreparesTheVersionAgain(t *testing.T) {
	f := newTenant("old")
	f.ends["PUBLISH"] = "BLOCKED"
	f.results["PUBLISH"] = `{}`
	_, err := Activate(f, "new", yes, nil)
	if err == nil || f.active != "old" {
		t.Fatal(err)
	}
	f.history[len(f.history)-1].ErrorCode = "PUBLICATION_BASELINE_CHANGED"
	f.ends["PUBLISH"] = ""
	f.results["PUBLISH"] = `{"followUpState":"SUCCEEDED"}`
	if _, err := Activate(f, "new", yes, nil); err != nil || f.active != "new" {
		t.Fatal(err)
	}
	if got := strings.Join(f.starts, ","); got != "PREPARE_RELEASE 4 h old,PREPARE_RUNTIME 4 h old,PUBLISH 4 h old,PREPARE_RUNTIME 4 h old,PUBLISH 4 h old" {
		t.Fatal(got)
	}
}

func TestRuntimePreparationMustGrantPublication(t *testing.T) {
	f := newTenant("old")
	f.results["PREPARE_RUNTIME"] = `{"publicationReady":false}`
	if _, err := Activate(f, "new", yes, nil); err == nil || !strings.Contains(err.Error(), "publication readiness") || f.active != "old" {
		t.Fatal(err)
	}
}

func TestAFailedFollowUpIsRetriedOnTheNextRun(t *testing.T) {
	f := newTenant("old")
	f.results["PUBLISH"] = `{"followUpState":"FAILED"}`
	_, err := Activate(f, "new", yes, nil)
	if err == nil || !strings.Contains(err.Error(), "synchronization after publication failed") || f.active != "new" {
		t.Fatal(err)
	}
	f.results["PUBLISH"] = `{"followUpState":"SUCCEEDED"}`
	r, err := Activate(f, "new", func(Review) error { t.Fatal("no question when already active"); return nil }, nil)
	if err != nil || r.String("state") != "FOLLOW_UP_COMPLETED" || !strings.HasSuffix(f.starts[len(f.starts)-1], "PUBLISH 4 h new") {
		t.Fatal(r, err, f.starts)
	}
}

func TestResolveFindsTheVersionHoldingThisCheckout(t *testing.T) {
	f := &fake{list: []Entry{entry("active", "other", "1"), entry("pushed", "local-hash", "1")}}
	if id, err := Resolve(f, nil, ""); err != nil || id != "pushed" {
		t.Fatal(id, err)
	}
	f = &fake{list: []Entry{entry("active", "other", "1")}}
	if _, err := Resolve(f, nil, ""); err == nil || !strings.Contains(err.Error(), "mozaik push") {
		t.Fatal(err)
	}
}

// maintenanceFake refuses the review as the tenant does in maintenance.
type maintenanceFake struct{ *tenantFake }

func (m maintenanceFake) Review(string) (Review, error) {
	return Review{}, decoded(response{status: 503, body: []byte("TENANT_MAINTENANCE")}, "Reviewing the activation", nil)
}

func TestAnActivationStoppedInMaintenanceIsResumedWithItsOwnProof(t *testing.T) {
	f := newTenant("old")
	old := "old"
	f.history = []Operation{
		{ID: "r1", Kind: "PREPARE_RELEASE", State: "SUCCEEDED", Revision: "4", PackageHash: "h", ExpectedActiveConfigurationID: &old},
		{ID: "p1", Kind: "PREPARE_RUNTIME", State: "FAILED", ErrorCode: "ASSESSMENT_FAILED", Revision: "4", PackageHash: "h", ExpectedActiveConfigurationID: &old},
	}
	f.list = []Entry{{Configuration: Configuration{ID: "old"}, ActiveConfigurationID: "old"},
		{Configuration: Configuration{ID: "new", Status: "VALIDATED"}, ActiveConfigurationID: "old"}}
	m := maintenanceFake{f}
	id, err := Stopped(m)
	if err != nil || id != "new" {
		t.Fatal(id, err)
	}
	var progress []string
	r, err := Activate(m, id, func(Review) error { t.Fatal("nothing to review in maintenance"); return nil },
		func(s string) { progress = append(progress, s) })
	if err != nil || r.String("state") != "ACTIVATED" || f.active != "new" {
		t.Fatal(r, err)
	}
	if strings.Join(f.starts, ",") != "PREPARE_RUNTIME 4 h old,PUBLISH 4 h old" {
		t.Fatal(f.starts)
	}
	if !strings.Contains(progress[0], "resuming the stopped activation of 2.0.0 (ASSESSMENT_FAILED)") {
		t.Fatal(progress)
	}
}

func TestAMaintenanceRefusalSaysHowToResume(t *testing.T) {
	err := decoded(response{status: 503, body: []byte("TENANT_MAINTENANCE")}, "Building the package", nil)
	if !InMaintenance(err) || !strings.Contains(err.Error(), "configuration maintenance") || !strings.Contains(err.Error(), "mozaik activate --yes") {
		t.Fatal(err)
	}
	if InMaintenance(decoded(response{status: 503, body: []byte("busy")}, "x", nil)) {
		t.Fatal("only TENANT_MAINTENANCE")
	}
}
