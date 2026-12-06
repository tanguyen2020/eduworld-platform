package contractv1client

import (
	"testing"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/config"
)

// ADR-0110: the contract_v1 side (scheduler, webhook, SIS calls at login) is off unless EW_SIS_CONTRACT_ENABLED is
// a true boolean; an absent or malformed value keeps it off.
func TestConfigContractEnabledDefaultsOff(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  bool
	}{{"", false}, {"false", false}, {"yes-please", false}, {"true", true}, {"1", true}} {
		env := map[string]string{"EW_SIS_SECRETS_DIR": t.TempDir(), "EW_SIS_CONTRACT_ENABLED": tc.value}
		cfg, err := ConfigFrom(config.FromGetenv(func(k string) string { return env[k] }))
		if err != nil {
			t.Fatal(err)
		}
		if cfg.ContractEnabled != tc.want {
			t.Errorf("EW_SIS_CONTRACT_ENABLED=%q: ContractEnabled=%v, want %v", tc.value, cfg.ContractEnabled, tc.want)
		}
	}
}
