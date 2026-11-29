// hlsPlayerModel (F058 T039, F058-AC-21, TC-VID-004, VIDEO_LEARNING §2, pure): the state machine of the preview player
// of the Video Manager — which source plays (HLS through the browser's own player, then hls.js where the browser has
// Media Source Extensions but no native HLS, then the MP4 variant; a fatal error moves to the next source), the pause
// at each embedded question (a cue fires when playback CROSSES its time, or when a seek lands on it; a jump over a cue
// does not fire it), the subtitle language shown (or off) and the chapter at the playhead. No DOM here: the component
// (HlsPreviewPlayer) applies the effects (pause, snap to the cue time, track modes, source).
import type { Chapter, Cue, Subtitle } from '../../validators/videoRules';

/** A media variant of getMediaAsset (`MediaAsset.variants[]`): signed URL of the CDN, never built here (ADR-0044). */
export interface VariantRef {
  variant: string;
  url?: string;
}

export type SourceKind = 'native-hls' | 'hls.js' | 'mp4';

export interface Source {
  kind: SourceKind;
  /** Variant name of the asset (hls_720, mp4_720…). */
  variant: string;
  url: string;
}

/** What the browser can do (detected once by the component; injected by the tests). */
export interface PlaybackCapabilities {
  /** `<video>` plays an HLS playlist itself (Safari, recent Chromium): no cross-origin XHR, no extra code. */
  nativeHls: boolean;
  /** Media Source Extensions with H.264: hls.js can play HLS. */
  mse: boolean;
}

const HLS_MIME = 'application/vnd.apple.mpegurl';
const H264_MSE = 'video/mp4; codecs="avc1.42E01E,mp4a.40.2"';

/** Detects the capabilities of this browser (no side effect). */
export function detectCapabilities(): PlaybackCapabilities {
  const probe = typeof document === 'undefined' ? null : document.createElement('video');
  const nativeHls = !!probe && typeof probe.canPlayType === 'function' && probe.canPlayType(HLS_MIME) !== '';
  const ms = (globalThis as { MediaSource?: { isTypeSupported?: (t: string) => boolean } }).MediaSource;
  const mse = !!ms && typeof ms.isTypeSupported === 'function' && ms.isTypeSupported(H264_MSE);
  return { nativeHls, mse };
}

/** Height of a variant name (`hls_720` → 720, `mp4_720` → 720), 0 when it has none. */
const heightOf = (v: string) => Number(/_(\d+)$/.exec(v)?.[1] ?? 0);
const byHeightDesc = (a: VariantRef, b: VariantRef) => heightOf(b.variant) - heightOf(a.variant);

/**
 * Candidate sources in play order: the best HLS variant (hls_720, then hls_360…) through the native player when the
 * browser has one, else through hls.js when MSE exists; then the best MP4 variant (the fallback of F058-AC-21). A
 * browser without native HLS and without MSE gets the MP4 only. Variants without a URL are skipped.
 */
export function pickSources(variants: readonly VariantRef[] | undefined, caps: PlaybackCapabilities): Source[] {
  const withUrl = (variants ?? []).filter((v): v is VariantRef & { url: string } => !!v.url);
  const hls = withUrl.filter((v) => v.variant.startsWith('hls')).sort(byHeightDesc)[0];
  const mp4 = withUrl.filter((v) => v.variant.startsWith('mp4')).sort(byHeightDesc)[0];
  const out: Source[] = [];
  if (hls && caps.nativeHls) out.push({ kind: 'native-hls', variant: hls.variant, url: hls.url });
  else if (hls && caps.mse) out.push({ kind: 'hls.js', variant: hls.variant, url: hls.url });
  if (mp4) out.push({ kind: 'mp4', variant: mp4.variant, url: mp4.url });
  return out;
}

/** Largest playhead step still read as playback (timeupdate ≈ 4 Hz, rate ≤ 1.5, a throttled tab ≈ 1 Hz). */
export const CROSS_WINDOW_MS = 3_000;

export interface PlayerState {
  /** Index of the playing source in `pickSources(...)`; = length when every source failed. */
  source: number;
  /** Playhead seen last (ms); -1 before the first update, so a cue at 0 fires. */
  lastMs: number;
  /** The embedded question the player is paused at (cue panel open), or null. */
  cue: Cue | null;
  /** Subtitle language shown, null = off. */
  subtitle: string | null;
}

export type PlayerAction =
  | { type: 'time'; ms: number }
  | { type: 'seek'; ms: number }
  | { type: 'resume' }
  | { type: 'subtitle'; language: string | null }
  | { type: 'sourceFailed' };

/** The default subtitle of the activity (exactly one `is_default`, F058-AC-17), else off. */
export function initialSubtitle(subtitles: readonly Subtitle[] | undefined): string | null {
  return (subtitles ?? []).find((s) => s.is_default)?.language ?? null;
}

export function initialState(subtitles?: readonly Subtitle[]): PlayerState {
  return { source: 0, lastMs: -1, cue: null, subtitle: initialSubtitle(subtitles) };
}

/** The earliest cue crossed by a playback step (lastMs, ms]. */
function crossed(cues: readonly Cue[], lastMs: number, ms: number): Cue | null {
  if (ms <= lastMs || ms - lastMs > CROSS_WINDOW_MS) return null;
  let hit: Cue | null = null;
  for (const c of cues) if (c.at_ms > lastMs && c.at_ms <= ms && (!hit || c.at_ms < hit.at_ms)) hit = c;
  return hit;
}

/**
 * One step of the player. `time`: a playhead update while playing — crossing a cue pauses at it (state.cue set,
 * playhead pinned to the cue time so it does not fire again after Tiếp tục); updates while paused at a cue are
 * ignored. `seek`: the author moved the playhead (chapter button, native controls) — the open cue closes and a cue
 * exactly at the target fires on the next update. `resume`: Tiếp tục (or the native play button) after a cue.
 */
export function playerReducer(cues: readonly Cue[]) {
  return (state: PlayerState, action: PlayerAction): PlayerState => {
    switch (action.type) {
      case 'time': {
        if (state.cue) return state;
        const hit = crossed(cues, state.lastMs, action.ms);
        if (hit) return { ...state, cue: hit, lastMs: hit.at_ms };
        return action.ms === state.lastMs ? state : { ...state, lastMs: action.ms };
      }
      case 'seek':
        return { ...state, cue: null, lastMs: action.ms - 1 };
      case 'resume':
        return state.cue ? { ...state, cue: null } : state;
      case 'subtitle':
        return state.subtitle === action.language ? state : { ...state, subtitle: action.language };
      case 'sourceFailed':
        return { ...state, source: state.source + 1 };
    }
  };
}

/** The chapter at the playhead (start ≤ ms < end), for aria-current of the chapter list. */
export function chapterAt(chapters: readonly Chapter[] | undefined, ms: number): Chapter | undefined {
  return (chapters ?? []).find((c) => c.start_ms <= ms && ms < c.end_ms);
}

/** mm:ss of a time in ms (01:30 for 90 000). */
export function clock(ms: number): string {
  const s = Math.max(0, Math.floor(ms / 1000));
  return `${String(Math.floor(s / 60)).padStart(2, '0')}:${String(s % 60).padStart(2, '0')}`;
}
