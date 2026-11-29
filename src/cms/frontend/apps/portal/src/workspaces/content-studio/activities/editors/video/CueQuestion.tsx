// CueQuestion (F058 T039, F058-AC-21, ADR-0016, R6): body of the cue panel of the video preview — the embedded question
// as the server preview session of the SAVED version renders it (createLearningPreviewSession, QuestionRender without
// answers, no attempt / learning event / XP, ADR-0031), created only when the author asks for it. A new activity (not
// saved yet) or a cue whose question is not in the saved version shows a hint instead; nothing of the draft is sent.
import { QuestionPreview, type RichContent } from '@eduworld/ops-ui/content';
import { Button, Skeleton, Typography } from 'antd';
import { useTranslation } from 'react-i18next';
import { ActionGate } from '../../../../../permissions/ActionGate';
import { ProblemMessage } from '../../../../../shell/ProblemMessage';
import { usePreviewSession, type PreviewLang } from '../../../preview/usePreview';
import type { Cue } from '../../validators/videoRules';

export interface SavedVersion {
  contentId: string;
  version: number;
  contentLanguage: PreviewLang;
}

export interface CueQuestionProps {
  cue: Cue;
  saved?: SavedVersion;
  /** The author asked to see the questions (kept by the editor across cues: one preview session per version). */
  shown: boolean;
  onShow: () => void;
}

export function CueQuestion({ cue, saved, shown, onShow }: CueQuestionProps) {
  const { t } = useTranslation();
  const lang = saved?.contentLanguage ?? 'vi';
  const s = usePreviewSession({ contentType: 'activity', contentId: saved?.contentId ?? '' }, saved?.version ?? 0, lang, !!saved && shown);
  if (!saved) return <Typography.Text type="secondary">{t('content_studio.activity.video.player.cueSaveFirst')}</Typography.Text>;
  if (!shown)
    return (
      <ActionGate actionKey="action.content_studio.reviews.preview">
        <Button size="small" onClick={onShow}>
          {t('content_studio.activity.video.player.cueShowQuestion')}
        </Button>
      </ActionGate>
    );
  if (s.isPending) return <Skeleton active paragraph={{ rows: 2 }} />;
  if (s.error) return <ProblemMessage error={s.error} />;
  const item = (s.data.items ?? []).find((i) => i.question_version_id === cue.question_version_id);
  if (!item) return <Typography.Text type="secondary">{t('content_studio.activity.video.player.cueQuestionMissing')}</Typography.Text>;
  // module learning sends the stem next to render_payload (not declared in QuestionRender yet); older payloads carry it inside
  const stem = (item as { stem?: RichContent }).stem ?? (item.render_payload as { stem?: RichContent }).stem;
  return (
    <div data-testid="preview-cue-question">
      <QuestionPreview type={item.type} stem={stem} renderPayload={item.render_payload} language={lang} contentLanguage={saved.contentLanguage} />
    </div>
  );
}
