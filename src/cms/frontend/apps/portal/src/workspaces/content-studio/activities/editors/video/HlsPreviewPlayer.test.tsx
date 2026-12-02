// F058 T039 — F058-AC-21 (TC-VID-004): the HLS preview player of the Video Manager — the state machine (source order
// and fallback, pause at each cue / resume, a jump over a cue, subtitle on/off, chapter at the playhead) and the
// component on jsdom: native HLS, hls.js (injected stand-in, MOCK — AGENTS R17), MP4 fallback after a fatal error,
// the pause at the 01:30 cue with the focus on "Tiếp tục", subtitles on/off, chapter seek. The real browser path
// (segments 200 through the CDN, pause at 01:30) is the Playwright suite content-studio/activity-video-hls.spec.ts.
import { act, fireEvent, render, screen, within } from '@testing-library/react';
import { I18nextProvider } from 'react-i18next';
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';
import { createI18n } from '../../../../../i18n';
import type { Cue } from '../../validators/videoRules';
import { HlsPreviewPlayer, type HlsInstance, type HlsModule, type PlayerTrack } from './HlsPreviewPlayer';
import { chapterAt, clock, CROSS_WINDOW_MS, initialState, pickSources, playerReducer, type VariantRef } from './hlsPlayerModel';

const HLS720 = 'https://cdn.example.invalid/ew-media-private/t/tok/1/media/abc/hls_720/index.m3u8';
const HLS360 = 'https://cdn.example.invalid/ew-media-private/t/tok/1/media/abc/hls_360/index.m3u8';
const MP4 = 'https://cdn.example.invalid/ew-media-private/media/abc/mp4_720.mp4?md5=x&expires=1';
const VARIANTS: VariantRef[] = [
  { variant: 'ogv_480', url: 'https://cdn.example.invalid/o.ogv' },
  { variant: 'hls_360', url: HLS360 },
  { variant: 'mp4_720', url: MP4 },
  { variant: 'hls_720', url: HLS720 },
];
const CUE: Cue = { cue_id: 'cue-0130', at_ms: 90_000, question_version_id: 'qv-1', required: true, allow_skip_after_wrong: true };
const CUES: Cue[] = [CUE, { cue_id: 'cue-0150', at_ms: 150_000, required: false, allow_skip_after_wrong: false }];
const CHAPTERS = [
  { chapter_id: 'mo-dau', title: { vi: 'Mở đầu' }, start_ms: 0, end_ms: 90_000 },
  { chapter_id: 'luyen-tap', title: { vi: 'Luyện tập' }, start_ms: 90_000, end_ms: 200_000 },
];
const TRACKS: PlayerTrack[] = [
  { language: 'vi', url: 'https://cdn.example.invalid/vi.vtt', isDefault: true },
  { language: 'en', url: 'https://cdn.example.invalid/en.vtt' },
];
const NATIVE = { nativeHls: true, mse: true };
const MSE_ONLY = { nativeHls: false, mse: true };
const NONE = { nativeHls: false, mse: false };

describe('hlsPlayerModel — sources', () => {
  it('native HLS first (best height), then the MP4 fallback', () => {
    expect(pickSources(VARIANTS, NATIVE)).toEqual([
      { kind: 'native-hls', variant: 'hls_720', url: HLS720 },
      { kind: 'mp4', variant: 'mp4_720', url: MP4 },
    ]);
  });
  it('hls.js when the browser has MSE but no native HLS; MP4 only without either', () => {
    expect(pickSources(VARIANTS, MSE_ONLY).map((s) => s.kind)).toEqual(['hls.js', 'mp4']);
    expect(pickSources(VARIANTS, NONE).map((s) => s.kind)).toEqual(['mp4']);
  });
  it('MP4 when the asset has no HLS variant (or no URL); nothing when neither exists', () => {
    expect(pickSources([{ variant: 'hls_720' }, { variant: 'mp4_720', url: MP4 }], NATIVE)).toEqual([{ kind: 'mp4', variant: 'mp4_720', url: MP4 }]);
    expect(pickSources([{ variant: 'ogv_480', url: 'x' }], NATIVE)).toEqual([]);
    expect(pickSources(undefined, NATIVE)).toEqual([]);
  });
  it('a failed source moves to the next one', () => {
    const r = playerReducer(CUES);
    expect(r(initialState(), { type: 'sourceFailed' }).source).toBe(1);
  });
});

describe('hlsPlayerModel — cues, subtitles, chapters', () => {
  const r = playerReducer(CUES);
  const play = (from: ReturnType<typeof initialState>, ...ms: number[]) => ms.reduce((s, m) => r(s, { type: 'time', ms: m }), from);

  it('playback crossing 01:30 pauses at the cue, pinned to its time; updates while paused are ignored', () => {
    const s = play(r(initialState(), { type: 'seek', ms: 88_000 }), 88_000, 89_750, 90_120);
    expect(s.cue?.cue_id).toBe('cue-0130');
    expect(s.lastMs).toBe(90_000);
    expect(play(s, 90_300).cue?.cue_id).toBe('cue-0130');
  });
  it('Tiếp tục resumes without firing the same cue again; the next cue fires later', () => {
    const paused = play(r(initialState(), { type: 'seek', ms: 89_000 }), 89_000, 90_100);
    const resumed = r(paused, { type: 'resume' });
    expect(resumed.cue).toBeNull();
    expect(play(resumed, 90_000, 90_250, 91_000).cue).toBeNull();
    const s = play(r(resumed, { type: 'seek', ms: 149_000 }), 149_000, 149_900, 150_100);
    expect(s.cue?.cue_id).toBe('cue-0150');
  });
  it('a seek landing exactly on a cue (chapter 2 starts at 01:30) fires it on the next update', () => {
    const s = play(r(initialState(), { type: 'seek', ms: 90_000 }), 90_000);
    expect(s.cue?.cue_id).toBe('cue-0130');
  });
  it('a jump over a cue (seek, or a step longer than the playback window) does not fire it', () => {
    expect(play(r(initialState(), { type: 'seek', ms: 120_000 }), 120_000, 120_250).cue).toBeNull();
    expect(play(initialState(), 1_000, 1_000 + CROSS_WINDOW_MS + 90_000).cue).toBeNull();
  });
  it('a cue at 0 fires on the first update', () => {
    expect(playerReducer([{ cue_id: 'c0', at_ms: 0 }])(initialState(), { type: 'time', ms: 0 }).cue?.cue_id).toBe('c0');
  });
  it('a seek closes the open cue panel', () => {
    const paused = play(r(initialState(), { type: 'seek', ms: 89_000 }), 89_000, 90_100);
    expect(r(paused, { type: 'seek', ms: 10_000 }).cue).toBeNull();
  });
  it('subtitles: the default track first, then on/off per language', () => {
    const s = initialState([{ language: 'vi', is_default: true }, { language: 'en' }]);
    expect(s.subtitle).toBe('vi');
    expect(r(s, { type: 'subtitle', language: null }).subtitle).toBeNull();
    expect(r(s, { type: 'subtitle', language: 'en' }).subtitle).toBe('en');
    expect(initialState([{ language: 'en' }]).subtitle).toBeNull();
  });
  it('chapter at the playhead and mm:ss', () => {
    expect(chapterAt(CHAPTERS, 89_999)?.chapter_id).toBe('mo-dau');
    expect(chapterAt(CHAPTERS, 90_000)?.chapter_id).toBe('luyen-tap');
    expect(chapterAt(CHAPTERS, 200_000)).toBeUndefined();
    expect(clock(90_000)).toBe('01:30');
    expect(clock(200_000)).toBe('03:20');
  });
});

// ---- component (jsdom) ----

/** MOCK (test only, AGENTS R17): jsdom has no media pipeline — play/pause/currentTime/textTracks are stand-ins. */
interface FakeTrack {
  language: string;
  mode: TextTrackMode;
}
function mockMedia() {
  const pause = vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(function (this: HTMLMediaElement) {
    (this as unknown as { _paused: boolean })._paused = true;
  });
  const play = vi.spyOn(HTMLMediaElement.prototype, 'play').mockImplementation(function (this: HTMLMediaElement) {
    (this as unknown as { _paused: boolean })._paused = false;
    return Promise.resolve();
  });
  const times = new WeakMap<HTMLMediaElement, number>();
  const tracks = new WeakMap<HTMLMediaElement, FakeTrack[]>();
  const listeners = new WeakMap<HTMLMediaElement, Set<() => void>>();
  const on = (v: HTMLMediaElement) => {
    if (!listeners.has(v)) listeners.set(v, new Set());
    return listeners.get(v)!;
  };
  Object.defineProperty(HTMLMediaElement.prototype, 'currentTime', {
    configurable: true,
    get(this: HTMLMediaElement) {
      return times.get(this) ?? 0;
    },
    set(this: HTMLMediaElement, v: number) {
      times.set(this, v);
    },
  });
  Object.defineProperty(HTMLMediaElement.prototype, 'textTracks', {
    configurable: true,
    get(this: HTMLMediaElement) {
      // one fake TextTrack per <track> child, kept per element
      const known = tracks.get(this) ?? [];
      const langs = [...this.querySelectorAll('track')].map((t) => t.getAttribute('srclang') ?? '');
      const list = langs.map((l) => known.find((k) => k.language === l) ?? { language: l, mode: 'disabled' as TextTrackMode });
      tracks.set(this, list);
      return Object.assign(list, { addEventListener: (_t: string, l: () => void) => on(this).add(l), removeEventListener: (_t: string, l: () => void) => on(this).delete(l) });
    },
  });
  /** The browser changes a track mode by itself (automatic selection, native captions menu) and fires `change`. */
  const browserSets = (v: HTMLMediaElement, language: string) => {
    for (const t of tracks.get(v) ?? []) t.mode = t.language === language ? 'showing' : 'disabled';
    act(() => on(v).forEach((l) => l()));
  };
  return { pause, play, tracksOf: (v: HTMLMediaElement) => tracks.get(v) ?? [], browserSets };
}

/** MOCK (test only): stand-in of hls.js recording what the player asks of it. */
function fakeHls(supported = true) {
  const instances: { url?: string; media?: HTMLMediaElement; destroyed: boolean; error?: (e: string, d: { fatal?: boolean }) => void }[] = [];
  class FakeHls implements HlsInstance {
    static Events = { ERROR: 'hlsError' };
    static isSupported = () => supported;
    rec: (typeof instances)[number] = { destroyed: false };
    constructor() {
      instances.push(this.rec);
    }
    loadSource(url: string) {
      this.rec.url = url;
    }
    attachMedia(m: HTMLMediaElement) {
      this.rec.media = m;
    }
    on(_e: string, l: (e: string, d: { fatal?: boolean }) => void) {
      this.rec.error = l;
    }
    destroy() {
      this.rec.destroyed = true;
    }
  }
  return { module: FakeHls as unknown as HlsModule, instances };
}

let i18n: Awaited<ReturnType<typeof createI18n>>;
beforeAll(async () => {
  i18n = await createI18n('vi-VN');
});
let media: ReturnType<typeof mockMedia>;
beforeEach(() => {
  media = mockMedia();
});
afterEach(() => {
  vi.restoreAllMocks();
});

function renderPlayer(props: Partial<Parameters<typeof HlsPreviewPlayer>[0]> = {}) {
  const view = render(
    <I18nextProvider i18n={i18n}>
      <HlsPreviewPlayer variants={VARIANTS} chapters={CHAPTERS} cues={CUES} tracks={TRACKS} capabilities={NATIVE} {...props} />
    </I18nextProvider>,
  );
  const video = () => view.container.querySelector('video')!;
  /** Moves the playhead like playback does (timeupdate). */
  const tick = (s: number) =>
    act(() => {
      video().currentTime = s;
      fireEvent.timeUpdate(video());
    });
  return { ...view, video, tick };
}

describe('HlsPreviewPlayer (F058-AC-21, TC-VID-004)', () => {
  it('native HLS: the <video> plays the hls_720 playlist itself, with the vi/en tracks and the source shown', () => {
    const { video } = renderPlayer();
    expect(video().getAttribute('src')).toBe(HLS720);
    expect(screen.getByTestId('preview-source')).toHaveAttribute('data-kind', 'native-hls');
    expect(screen.getByTestId('preview-source')).toHaveTextContent('HLS');
    expect([...video().querySelectorAll('track')].map((t) => t.getAttribute('srclang'))).toEqual(['vi', 'en']);
  });

  it('CORS mode without credentials (F058-HLS-1): the media and the cross-origin VTT tracks of the CDN load as anonymous CORS requests', () => {
    // a <track> of another origin loads only in CORS mode (crossorigin on the <video>); "anonymous": no cookie or
    // credential ever goes to the CDN (DEPLOYMENT §9: the CDN echoes the portal origin, never with credentials)
    for (const capabilities of [NATIVE, MSE_ONLY, NONE]) {
      const { video, unmount } = renderPlayer({ capabilities, loadHls: () => new Promise<HlsModule>(() => undefined) });
      expect(video().getAttribute('crossorigin'), JSON.stringify(capabilities)).toBe('anonymous');
      unmount();
    }
  });

  it('hls.js when there is no native HLS: attach + load the playlist; a fatal error falls back to the MP4 variant', async () => {
    const hls = fakeHls();
    const { video } = renderPlayer({ capabilities: MSE_ONLY, loadHls: () => Promise.resolve(hls.module) });
    expect(screen.getByTestId('preview-source')).toHaveAttribute('data-kind', 'hls.js');
    await vi.waitFor(() => expect(hls.instances[0]?.url).toBe(HLS720));
    expect(hls.instances[0]!.media).toBe(video());
    expect(video().getAttribute('src')).toBeNull();
    // a non-fatal error is left to hls.js
    act(() => hls.instances[0]!.error!('hlsError', { fatal: false }));
    expect(screen.getByTestId('preview-source')).toHaveAttribute('data-kind', 'hls.js');
    act(() => hls.instances[0]!.error!('hlsError', { fatal: true }));
    expect(hls.instances[0]!.destroyed).toBe(true);
    expect(screen.getByTestId('preview-source')).toHaveAttribute('data-kind', 'mp4');
    expect(video().getAttribute('src')).toBe(MP4);
    expect(screen.getByTestId('preview-fallback')).toBeInTheDocument();
  });

  it('hls.js not supported or not loadable → MP4', async () => {
    renderPlayer({ capabilities: MSE_ONLY, loadHls: () => Promise.resolve(fakeHls(false).module) });
    await vi.waitFor(() => expect(screen.getByTestId('preview-source')).toHaveAttribute('data-kind', 'mp4'));
  });

  it('native HLS error → MP4; MP4 error → the error message (no source left)', () => {
    const { video } = renderPlayer();
    fireEvent.error(video());
    expect(video().getAttribute('src')).toBe(MP4);
    fireEvent.error(video());
    expect(screen.getByTestId('preview-error')).toBeInTheDocument();
  });

  it('no HLS and no MP4 variant → "chưa có biến thể"', () => {
    renderPlayer({ variants: [{ variant: 'ogv_480', url: 'x' }] });
    expect(screen.getByText('Chưa có biến thể HLS hoặc MP4 để xem trước (video đang xử lý?).')).toBeInTheDocument();
  });

  it('pauses exactly at the 01:30 cue: panel with the cue, focus on Tiếp tục, playhead snapped to 90 s; Tiếp tục resumes once', () => {
    const { video, tick } = renderPlayer({ renderCue: (c) => <span data-testid="cue-body">{c.cue_id}</span> });
    fireEvent.click(screen.getByRole('button', { name: /Mở đầu/ }));
    tick(88.0);
    tick(89.75);
    expect(screen.queryByTestId('preview-cue')).toBeNull();
    tick(90.2);
    const panel = screen.getByTestId('preview-cue');
    expect(panel).toHaveTextContent('Video dừng tại câu hỏi chèn cue-0130 (01:30).');
    expect(panel).toHaveTextContent('Bắt buộc');
    expect(within(panel).getByTestId('cue-body')).toHaveTextContent('cue-0130');
    expect(media.pause).toHaveBeenCalled();
    expect(video().currentTime).toBe(90);
    const cont = within(panel).getByRole('button', { name: 'Tiếp tục' });
    expect(cont).toHaveFocus();
    // the player's own snap is not an author seek: the panel stays
    fireEvent.seeking(video());
    expect(screen.getByTestId('preview-cue')).toBeInTheDocument();
    fireEvent.click(cont);
    expect(media.play).toHaveBeenCalled();
    expect(screen.queryByTestId('preview-cue')).toBeNull();
    tick(90.25);
    tick(91);
    expect(screen.queryByTestId('preview-cue')).toBeNull();
  });

  it('chapter list: a chapter button seeks to its start (aria-current follows the playhead); chapter 2 at 01:30 then play → the cue', () => {
    const { video, tick } = renderPlayer();
    const nav = screen.getByRole('navigation', { name: 'Danh sách chương' });
    fireEvent.click(within(nav).getByRole('button', { name: 'Luyện tập · 01:30' }));
    expect(video().currentTime).toBe(90);
    tick(90);
    expect(within(nav).getByRole('button', { name: 'Luyện tập · 01:30' })).toHaveAttribute('aria-current', 'true');
    expect(screen.getByTestId('preview-cue')).toHaveTextContent('cue-0130');
  });

  it('a jump past the cue with the native controls does not stop there', () => {
    const { video, tick } = renderPlayer();
    tick(10);
    act(() => {
      video().currentTime = 120;
      fireEvent.seeking(video());
    });
    tick(120);
    tick(120.25);
    expect(screen.queryByTestId('preview-cue')).toBeNull();
  });

  it('subtitles on/off: the default vi track shows, en switches, Tắt disables every track', () => {
    const { video } = renderPlayer();
    const group = screen.getByTestId('preview-subtitles');
    const modes = () => Object.fromEntries(media.tracksOf(video()).map((t) => [t.language, t.mode]));
    expect(modes()).toEqual({ vi: 'showing', en: 'disabled' });
    fireEvent.click(within(group).getByText('en'));
    expect(modes()).toEqual({ vi: 'disabled', en: 'showing' });
    fireEvent.click(within(group).getByText('Tắt'));
    expect(modes()).toEqual({ vi: 'disabled', en: 'disabled' });
    fireEvent.click(within(group).getByText('vi'));
    expect(modes()).toEqual({ vi: 'showing', en: 'disabled' });
  });

  it('the chosen subtitle stays authoritative: a track the browser turns on by itself is set back (E2E: Chromium showed en over the default vi)', () => {
    const { video } = renderPlayer();
    const modes = () => Object.fromEntries(media.tracksOf(video()).map((t) => [t.language, t.mode]));
    media.browserSets(video(), 'en');
    expect(modes()).toEqual({ vi: 'showing', en: 'disabled' });
    expect(within(screen.getByTestId('preview-subtitles')).getByText('vi').closest('label')).toHaveClass('ant-segmented-item-selected');
  });

  it('a subtitle without a loaded vtt variant is listed but cannot be chosen (no <track>)', () => {
    const { video } = renderPlayer({ tracks: [{ language: 'vi', url: TRACKS[0]!.url, isDefault: true }, { language: 'en' }] });
    expect(video().querySelectorAll('track')).toHaveLength(1);
    expect(within(screen.getByTestId('preview-subtitles')).getByText('en').closest('label')).toHaveClass('ant-segmented-item-disabled');
  });
});
