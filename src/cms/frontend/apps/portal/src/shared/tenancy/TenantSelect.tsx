// Tenant picker of the platform dialogs (workspace D: assign, clone, settings, research; the shared
// AssignToTenantsDialog also opened from workspace A) over listTenants with search (`q` maxLength) and cursor paging.
import { SearchSelect } from '@eduworld/ops-ui';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { clampTenantSearch, loadMoreOnScroll, useTenantOptions } from '../api/hooks/useTenantOptions';
import { tenantLabel } from '../../shell/TenantControls';

/**
 * Tenant picker (assign: several tenants; clone: one source, one target). `exclude` hides tenants (the clone source
 * from the target list). No "all tenants" entry: a write always names its tenants (ADMIN_PORTAL §2.5).
 */
export function TenantSelect({ value, onChange, multiple, exclude = [], ariaLabel, maxCount, allowClear, placeholder }: {
  value?: string | string[];
  onChange?: (v: string | string[]) => void;
  multiple?: boolean;
  exclude?: readonly string[];
  ariaLabel: string;
  maxCount?: number;
  allowClear?: boolean;
  /** Shown while nothing is picked (a filter without a visible label). */
  placeholder?: string;
}) {
  const { t } = useTranslation();
  const [search, setSearch] = useState('');
  const options = useTenantOptions(search, true);
  const items = (options.data ?? []).filter((x) => !exclude.includes(x.tenant_id)).map((x) => ({ value: x.tenant_id, label: tenantLabel(x, t) }));
  return (
    <SearchSelect
      aria-label={ariaLabel}
      mode={multiple ? 'multiple' : undefined}
      maxCount={multiple ? maxCount : undefined}
      allowClear={allowClear}
      placeholder={placeholder}
      value={value}
      onChange={onChange}
      showSearch
      filterOption={false}
      searchValue={search}
      onSearch={(v) => setSearch(clampTenantSearch(v))}
      loading={options.isFetching}
      truncated={options.truncated}
      onPopupScroll={loadMoreOnScroll(options)}
      options={items}
    />
  );
}
