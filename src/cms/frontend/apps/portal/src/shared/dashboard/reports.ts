// Report job types and polling cadence shared by the exports of workspace C (createLmsReport / createTenantReport) and
// workspace D (createPlatformReport): the job is polled while queued or running, and the file is only reached through
// the signed link of a succeeded job (F056-AC-14, AC-15, AC-18).
import type { components } from '../api/schema.gen';
import { REPORT_POLL_MS } from './limits';

type Schemas = components['schemas'];

export type ReportJob = Schemas['ReportJob'];
export type LmsReportRequest = Schemas['LmsReportRequest'];
export type ReportRequest = Schemas['ReportRequest'];
export type LearningSummary = Schemas['LearningSummary'];

export const isRunningJob = (j: ReportJob | undefined) => j?.status === 'queued' || j?.status === 'running';

/** Polling cadence of a job query: every REPORT_POLL_MS while queued/running, then stop. */
export const pollWhileRunning = (q: { state: { data?: ReportJob } }) => (isRunningJob(q.state.data) ? REPORT_POLL_MS : false);
