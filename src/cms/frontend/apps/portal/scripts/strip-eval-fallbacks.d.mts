// Types for strip-eval-fallbacks.mjs (used from the Vite TS config).
import type { Plugin } from 'vite';

export const EVAL_FALLBACKS: readonly { module: RegExp; find: string; replace: string }[];
export function stripEvalFallbacks(id: string, code: string): string | null;
export function stripEvalFallbacksPlugin(): Plugin;
