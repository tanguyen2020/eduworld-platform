// Clone wizard step 3 "Xem trước" (F057 T053, TC-UI-005): dependency graph with a conflict to fix (Tiếp locked), a
// clean graph, a cut graph and a module without preview (503) — Light / Dark / Compact. MOCK story data only (no API,
// no real tenant content).
import type { Meta, StoryObj } from '@storybook/react';
import { Divider, Flex } from 'antd';
import { withPortal } from '../../../shell/storyDecorator';
import type { TenantClonePreview } from '../api/clones';
import { summarizePreview } from './clonePreview';
import { ClonePreviewView } from './ClonePreviewStep';

// MOCK story data
const id = (n: number) => `0193a4d2-4444-7000-8000-${String(n).padStart(12, '0')}`;
const CONFLICT: TenantClonePreview = {
  source_tenant_id: id(90),
  target_tenant_id: id(91),
  resource_type: 'question_set',
  nodes: [
    { resource_type: 'question_set', resource_id: id(1), action: 'clone', root: true },
    { resource_type: 'question', resource_id: id(2), action: 'clone', root: false },
    { resource_type: 'question', resource_id: id(3), action: 'clone', root: false },
    { resource_type: 'media', resource_id: id(4), action: 'keep_reference', root: false },
    { resource_type: 'media', resource_id: id(5), action: 'conflict', root: false, reason_code: 'platform_not_assigned' },
    { resource_type: 'media', resource_id: id(6), action: 'conflict', root: false, reason_code: 'source_tenant_reference' },
  ],
  edges: [
    { from_resource_type: 'question_set', from_id: id(1), to_resource_type: 'question', to_id: id(2) },
    { from_resource_type: 'question_set', from_id: id(1), to_resource_type: 'question', to_id: id(3) },
    { from_resource_type: 'question', from_id: id(2), to_resource_type: 'media', to_id: id(4) },
    { from_resource_type: 'question', from_id: id(2), to_resource_type: 'media', to_id: id(5) },
    { from_resource_type: 'question', from_id: id(3), to_resource_type: 'media', to_id: id(6) },
  ],
  conflict_count: 2,
  truncated: false,
};
const CLEAN: TenantClonePreview = { ...CONFLICT, nodes: CONFLICT.nodes.slice(0, 4), edges: CONFLICT.edges.slice(0, 3), conflict_count: 0 };
const noop = () => {};

function Gallery() {
  return (
    <Flex vertical>
      <ClonePreviewView state={{ kind: 'ready', summary: summarizePreview(CONFLICT) }} onBack={noop} onNext={noop} onRetry={noop} />
      <Divider />
      <ClonePreviewView state={{ kind: 'ready', summary: summarizePreview(CLEAN) }} onBack={noop} onNext={noop} onRetry={noop} />
      <Divider />
      <ClonePreviewView state={{ kind: 'ready', summary: summarizePreview({ ...CLEAN, truncated: true }) }} onBack={noop} onNext={noop} onRetry={noop} />
      <Divider />
      <ClonePreviewView state={{ kind: 'unavailable' }} onBack={noop} onNext={noop} onRetry={noop} />
    </Flex>
  );
}

const meta: Meta<typeof ClonePreviewView> = {
  title: 'portal/PlatformAdmin/ClonePreviewStep',
  component: ClonePreviewView,
  decorators: [withPortal],
  render: () => <Gallery />,
};
export default meta;
type Story = StoryObj<typeof ClonePreviewView>;

export const Light: Story = { parameters: { opsTheme: { mode: 'light', density: 'default' } } };
export const Dark: Story = { parameters: { opsTheme: { mode: 'dark', density: 'default' } } };
export const Compact: Story = { parameters: { opsTheme: { mode: 'light', density: 'compact' } } };
