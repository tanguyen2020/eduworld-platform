// Scope switches of this version decided by ADR (display only; every block stays in the backend, R20).
// ADR-0110: SIS integration beyond CSV import is deferred — the contract_v1 provider API, webhooks, scheduled/triggered
// sync runs and the SIS connection screens (Integrations "SIS" tab, connection counts). CSV import of schools and
// students (menu.school_lms.sis_sync) stays. The deferred screens stay in the repo; the optional runtime config key
// `sisContractEnabled` (`/config.json`, dev VITE_SIS_CONTRACT_ENABLED; CONFIG_DEFAULTS sis_contract_enabled) brings them
// back. Absent or anything but `true` keeps them hidden.
import type { RuntimeConfig } from './api/types';

export function sisContractEnabled(config: Pick<RuntimeConfig, 'sisContractEnabled'>): boolean {
  return config.sisContractEnabled === true;
}
