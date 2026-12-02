// Types for csp.mjs (used from the Vite TS config).

export const CSP_DIRECTIVES: readonly string[];
export function cspSources(raw: string | undefined, name: string): string[];
export function portalCsp(config: { apiBaseUrl: string; apiInternalBaseUrl: string; gamePreviewUrl?: string }, env: Record<string, string | undefined>): string;
export function parseCsp(header: string): Record<string, string[]>;
