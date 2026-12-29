// curriculumPin (F053, Clarifications 2026-12-10 — pure): the curriculum version a document pins
// (`curriculum_version_id`, required by createLesson with topics/LOs). A picked topic gives the version of the current
// curriculum it comes from (T066); without a topic the version comes from the picked LOs (`LearningObjective.
// curriculum_version_id`). LOs of more than one version cannot be pinned together: the builder blocks with a message.
import type { EditorBlocker } from '@eduworld/ops-ui/content';

interface ObjectiveRef {
  objective_id: string;
  curriculum_version_id?: string;
}

/** Distinct curriculum versions of the picked LOs that the list knows (an LO missing from the list is skipped). */
export function objectiveVersions(picked: readonly string[], list: readonly ObjectiveRef[]): string[] {
  const byId = new Map(list.map((o) => [o.objective_id, o.curriculum_version_id]));
  const out: string[] = [];
  for (const id of picked) {
    const v = byId.get(id);
    if (v && !out.includes(v)) out.push(v);
  }
  return out;
}

/**
 * Version pinned by the document: the topic's when a topic is picked, else the only version of the LOs; undefined
 * when nothing pins one or the LOs span several versions (blocked by curriculumPinIssues).
 */
export function pinnedVersion(topicVersion: string | undefined, hasTopic: boolean, loVersions: readonly string[]): string | undefined {
  if (hasTopic) return topicVersion;
  return loVersions.length === 1 ? loVersions[0] : undefined;
}

export interface CurriculumPinState {
  topic_ids: readonly string[];
  objective_ids: readonly string[];
  /** Client only (never sent): versions of the picked LOs, set by DocMetaFields when the LOs change. */
  objective_versions?: readonly string[];
}

/** Blocker of a document whose LOs (without a topic) come from more than one curriculum version. */
export function curriculumPinIssues(s: CurriculumPinState, t: (k: string) => string): EditorBlocker[] {
  if (s.topic_ids.length || !s.objective_ids.length || (s.objective_versions?.length ?? 0) < 2) return [];
  return [{ field: 'objective_ids', message: t('content_studio.builder.issue.objectivesSpanVersions') }];
}
