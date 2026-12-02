// HlsPreviewPlayer (F058 T039, F058-AC-21, TC-VID-004, VIDEO_LEARNING §2): the preview player of the Video Manager.
// Plays the HLS variant of the asset — with the browser's own HLS player when it has one (Safari, recent Chromium: no
// cross-origin XHR), else with hls.js (light build, loaded only then) when Media Source Extensions exist — and falls
// back to the MP4 variant when HLS is absent, unsupported or fails. Pauses exactly at each embedded question (snaps to
// the cue time) and shows the cue panel (focus on "Tiếp tục"); subtitles on/off per language (WebVTT `<track>`);
// a chapter list that seeks. URLs are the signed CDN URLs of getMediaAsset (ADR-0044), never logged (R14). The cue
// panel shows only what `renderCue` gives — the question as the server preview renders it, without answers (R6).
// Logic lives in hlsPlayerModel (pure); this component only applies its effects to the <video>.
import { Alert, Button, Flex, Segmented, Space, Tag, Typography } from 'antd';
import { useEffect, useMemo, useReducer, useRef, type ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import type { Chapter, Cue } from '../../validators/videoRules';
import { chapterAt, clock, detectCapabilities, initialState, pickSources, playerReducer, type PlaybackCapabilities, type VariantRef } from './hlsPlayerModel';

/** The part of hls.js the player uses (typed here so tests can inject a stand-in). */
export interface HlsInstance {
  loadSource(url: string): void;
  attachMedia(media: HTMLMediaElement): void;
  on(event: string, listener: (event: string, data: { fatal?: boolean }) => void): void;
  destroy(): void;
}
export interface HlsModule {
  new (config?: Record<string, unknown>): HlsInstance;
  isSupported(): boolean;
  Events: { ERROR: string };
}

/** hls.js light (no alt-audio / subtitle / EME code: subtitles are <track> elements), in its own lazy chunk. */
const loadHlsJs = (): Promise<HlsModule> => import('hls.js/light').then((m) => m.default as unknown as HlsModule);

/** hls.js settings: no web worker (no blob: worker for the portal CSP), no debug log (the URLs carry the CDN token). */
const HLS_CONFIG = { enableWorker: false, debug: false };

export interface PlayerTrack {
  language: string;
  /** Signed URL of the `vtt` variant; absent while the subtitle asset is loading or has no variant. */
  url?: string;
  isDefault?: boolean;
}

export interface HlsPreviewPlayerProps {
  variants: readonly VariantRef[] | undefined;
  chapters?: readonly Chapter[];
  cues?: readonly Cue[];
  tracks?: readonly PlayerTrack[];
  /** Body of the cue panel (the question rendered by the server preview, never an answer). */
  renderCue?: (cue: Cue) => ReactNode;
  /** Injected by tests; detected otherwise. */
  capabilities?: PlaybackCapabilities;
  /** Injected by tests; the light build of hls.js otherwise. */
  loadHls?: () => Promise<HlsModule>;
}

const OFF = '__off__';
const SNAP_TOLERANCE_MS = 50;

export function HlsPreviewPlayer({ variants, chapters = [], cues = [], tracks = [], renderCue, capabilities, loadHls = loadHlsJs }: HlsPreviewPlayerProps) {
  const { t } = useTranslation();
  const ref = useRef<HTMLVideoElement>(null);
  const continueRef = useRef<HTMLButtonElement>(null);
  /** Cue time the player is snapping to: its own `seeking` event is not an author seek. */
  const snapTarget = useRef<number | null>(null);
  const caps = useMemo(() => capabilities ?? detectCapabilities(), [capabilities]);
  const sources = useMemo(() => pickSources(variants, caps), [variants, caps]);
  const reducer = useMemo(() => playerReducer(cues), [cues]);
  const [state, dispatch] = useReducer(reducer, tracks, (tr) => initialState(tr.map((x) => ({ language: x.language, is_default: x.isDefault }))));
  const src = sources[state.source];
  const kind = src?.kind;
  const url = src?.url;

  // hls.js path: attach on mount of the source, a fatal error (network, CORS, codec) moves to the next source.
  useEffect(() => {
    const v = ref.current;
    if (!v || kind !== 'hls.js' || !url) return;
    let hls: HlsInstance | null = null;
    let live = true;
    loadHls().then(
      (Hls) => {
        if (!live) return;
        if (!Hls.isSupported()) return dispatch({ type: 'sourceFailed' });
        hls = new Hls(HLS_CONFIG);
        hls.on(Hls.Events.ERROR, (_e, data) => {
          if (!data.fatal || !live) return;
          hls?.destroy();
          hls = null;
          dispatch({ type: 'sourceFailed' });
        });
        hls.attachMedia(v);
        hls.loadSource(url);
      },
      () => live && dispatch({ type: 'sourceFailed' }),
    );
    return () => {
      live = false;
      hls?.destroy();
    };
  }, [kind, url, loadHls]);

  // pause exactly at the cue: pause, snap the playhead to the cue time, move the focus to "Tiếp tục"
  useEffect(() => {
    const v = ref.current;
    if (!v || !state.cue) return;
    v.pause();
    snapTarget.current = state.cue.at_ms;
    try {
      v.currentTime = state.cue.at_ms / 1000;
    } catch {
      snapTarget.current = null; // media not seekable yet: stays where it paused
    }
    continueRef.current?.focus();
  }, [state.cue]);

  // subtitles: the chosen language showing, every other track disabled. The choice of the toggle is authoritative:
  // a mode the browser sets by itself (automatic track selection when tracks are added, native captions menu) is set
  // back, so the toggle always tells what is shown.
  useEffect(() => {
    const list = ref.current?.textTracks;
    if (!list) return;
    const apply = () => {
      for (let i = 0; i < list.length; i++) {
        const tt = list[i]!;
        const want: TextTrackMode = tt.language === state.subtitle ? 'showing' : 'disabled';
        if (tt.mode !== want) tt.mode = want;
      }
    };
    apply();
    if (!list.addEventListener) return;
    list.addEventListener('change', apply);
    list.addEventListener('addtrack', apply);
    return () => {
      list.removeEventListener('change', apply);
      list.removeEventListener('addtrack', apply);
    };
  }, [state.subtitle, tracks, url]);

  if (sources.length === 0) return <Typography.Text type="secondary">{t('content_studio.activity.video.previewUnavailable')}</Typography.Text>;

  const seekTo = (ms: number) => {
    const v = ref.current;
    if (!v) return;
    snapTarget.current = null;
    v.currentTime = ms / 1000;
    dispatch({ type: 'seek', ms });
  };
  const resume = () => {
    snapTarget.current = null;
    dispatch({ type: 'resume' });
    void ref.current?.play?.()?.catch?.(() => undefined);
  };
  const playhead = Math.max(0, state.lastMs);
  const current = chapterAt(chapters, playhead);
  const cue = state.cue;

  return (
    <Flex vertical gap="small" data-testid="video-preview">
      {src ? (
        <Space wrap>
          <Tag data-testid="preview-source" data-kind={src.kind} data-variant={src.variant}>
            {t(`content_studio.activity.video.player.source.${src.kind === 'hls.js' ? 'hlsjs' : src.kind === 'native-hls' ? 'native' : 'mp4'}`, { variant: src.variant })}
          </Tag>
          {state.source > 0 && <Typography.Text type="secondary" data-testid="preview-fallback">{t('content_studio.activity.video.player.fallback')}</Typography.Text>}
        </Space>
      ) : (
        <Alert type="error" showIcon data-testid="preview-error" message={t('content_studio.activity.video.player.error')} />
      )}
      {src && (
        <video
          ref={ref}
          // CORS mode without credentials: the VTT <track> of the CDN (another origin) loads only so; the CDN echoes
          // the portal origin and never allows credentials (DEPLOYMENT §9, F058-HLS-1)
          crossOrigin="anonymous"
          controls
          preload="metadata"
          src={src.kind === 'hls.js' ? undefined : src.url}
          aria-label={t('content_studio.activity.video.preview')}
          style={{ width: '100%' }}
          onTimeUpdate={(e) => dispatch({ type: 'time', ms: Math.round(e.currentTarget.currentTime * 1000) })}
          onSeeking={(e) => {
            const ms = Math.round(e.currentTarget.currentTime * 1000);
            if (snapTarget.current !== null && Math.abs(ms - snapTarget.current) <= SNAP_TOLERANCE_MS) {
              snapTarget.current = null;
              return;
            }
            dispatch({ type: 'seek', ms });
          }}
          onPlay={() => cue && dispatch({ type: 'resume' })}
          onError={() => src.kind !== 'hls.js' && dispatch({ type: 'sourceFailed' })}
        >
          {tracks.map((tr) =>
            tr.url ? <track key={tr.language} kind="subtitles" srcLang={tr.language} label={tr.language} src={tr.url} default={state.subtitle === tr.language} /> : null,
          )}
        </video>
      )}
      {tracks.length > 0 && (
        <Flex gap="small" align="center" wrap>
          <Typography.Text id="ew-preview-subtitles">{t('content_studio.activity.video.player.subtitles')}</Typography.Text>
          <Segmented
            aria-labelledby="ew-preview-subtitles"
            data-testid="preview-subtitles"
            value={state.subtitle ?? OFF}
            onChange={(v) => dispatch({ type: 'subtitle', language: v === OFF ? null : String(v) })}
            options={[
              { value: OFF, label: t('content_studio.activity.video.player.subtitlesOff') },
              ...tracks.map((tr) => ({ value: tr.language, label: tr.language, disabled: !tr.url })),
            ]}
          />
        </Flex>
      )}
      {chapters.length > 0 && (
        <nav aria-label={t('content_studio.activity.video.player.chapterList')} data-testid="preview-chapters">
          <Space wrap>
            {chapters.map((c) => (
              <Button key={c.chapter_id} size="small" type={current?.chapter_id === c.chapter_id ? 'primary' : 'default'} aria-current={current?.chapter_id === c.chapter_id ? 'true' : undefined} onClick={() => seekTo(c.start_ms)}>
                {t('content_studio.activity.video.player.chapter', { title: c.title?.vi ?? c.chapter_id, time: clock(c.start_ms) })}
              </Button>
            ))}
          </Space>
        </nav>
      )}
      {cue && (
        <Alert
          type="info"
          showIcon
          data-testid="preview-cue"
          message={t('content_studio.activity.video.cueReached', { id: cue.cue_id, time: clock(cue.at_ms) })}
          description={
            <Flex vertical gap="small">
              <Space wrap>
                <Tag>{t(cue.required ?? true ? 'content_studio.activity.video.player.cueRequired' : 'content_studio.activity.video.player.cueOptional')}</Tag>
                {(cue.allow_skip_after_wrong ?? true) && <Tag>{t('content_studio.activity.video.skipAfterWrong')}</Tag>}
              </Space>
              {renderCue?.(cue)}
            </Flex>
          }
          action={
            <Button ref={continueRef} size="small" type="primary" onClick={resume}>
              {t('content_studio.activity.video.continue')}
            </Button>
          }
        />
      )}
    </Flex>
  );
}
