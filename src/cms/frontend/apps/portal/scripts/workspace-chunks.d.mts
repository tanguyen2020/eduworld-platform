// Types for workspace-chunks.mjs (used from the Vite TS config).
import type { Plugin } from 'vite';

export interface WorkspaceChunk {
  file: string;
  facade: boolean;
  foreign: string[];
}

export const WORKSPACES: readonly string[];
export function workspaceIndexOf(id: string): string | null;
export function workspaceOfModule(id: string): string | null;
export function workspaceChunkFileName(chunk: { facadeModuleId: string | null; moduleIds: readonly string[] }): string;
export function describeWorkspaceChunks(chunks: readonly { fileName: string; facadeModuleId: string | null; moduleIds: readonly string[] }[]): Record<string, WorkspaceChunk[]>;
export function workspaceChunksPlugin(): Plugin;
