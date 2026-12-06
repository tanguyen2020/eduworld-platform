package projection_test

import (
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/projection"
)

// F003 T079 (OQ F014-6): one eduworld_projection_lag_seconds{module, projection} for every module, registered once per
// binary, the projection label being ref_<table>.
func TestObserveLag(t *testing.T) {
	reg := prometheus.NewRegistry()
	projection.RegisterLag(reg)
	projection.RegisterLag(reg) // a second module of the same binary
	projection.ObserveLag("game", "students", 2*time.Second)
	projection.ObserveLag("learning", "ref.tenants", 1500*time.Millisecond)
	projection.ObserveLag("game", "students", 3*time.Second) // last applied event wins
	projection.ObserveLag("", "students", time.Hour)         // ignored
	if got := testutil.ToFloat64(projection.LagGauge().WithLabelValues("game", "ref_students")); got != 3 {
		t.Fatalf("game ref_students = %v", got)
	}
	if got := testutil.ToFloat64(projection.LagGauge().WithLabelValues("learning", "ref_tenants")); got != 1.5 {
		t.Fatalf("learning ref_tenants = %v", got)
	}
	mfs, err := reg.Gather()
	if err != nil {
		t.Fatal(err)
	}
	if len(mfs) != 1 || mfs[0].GetName() != "eduworld_projection_lag_seconds" {
		t.Fatalf("gathered %v", mfs)
	}
	for _, m := range mfs[0].GetMetric() {
		if len(m.GetLabel()) != 2 || m.GetLabel()[0].GetName() != "module" || m.GetLabel()[1].GetName() != "projection" {
			t.Fatalf("labels = %v", m.GetLabel())
		}
	}
	if projection.LagLabel("ref_schools") != "ref_schools" {
		t.Fatal("LagLabel must not prefix twice")
	}
}
