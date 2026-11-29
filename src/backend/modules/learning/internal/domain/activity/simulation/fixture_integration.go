//go:build integration

package simulation

// WithFixtureTemplate is a TEST FIXTURE (R17) built only with the integration tag: it adds the template version d to the
// catalog (F066-AC-15 needs a template without checker, which no release ships yet) and returns the function restoring
// the shipped catalog. Not safe for parallel tests; the integration tests of the module run sequentially.
func WithFixtureTemplate(d Descriptor) (restore func()) {
	prev := catalog
	catalog = append(append([]Descriptor(nil), prev...), d)
	return func() { catalog = prev }
}
