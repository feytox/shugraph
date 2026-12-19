import dayjs from 'dayjs';
import utc from 'dayjs/plugin/utc';
import { http, HttpResponse } from 'msw';
import type { CurrentUser } from '@shugraph/app-header';
import type { CleanupDataInputBody, DataCleanupOutputBody, ErrorModel } from '@/api/client';
import { currentUser } from '@/mocks/currentUser';

dayjs.extend(utc);

export const DEFAULT_SCENARIOS = [
  'device_farm',
  'shared_address',
  'fast_chain',
  'ring',
  'without_group',
];

export const DEFAULT_CLEANUP_RESULT: DataCleanupOutputBody = {
  deleted_groups: 2,
  deleted_events: 14,
};

export const DEFAULT_RESET_RESULT: DataCleanupOutputBody = {
  deleted_groups: 5,
  deleted_events: 42,
};

export function createHandlers(scenarios: string[] = DEFAULT_SCENARIOS) {
  return [
    http.get('*/api/v1/whoami', () => HttpResponse.json<CurrentUser>(currentUser)),

    http.get('*/admin-api/v1/scenarios', () => HttpResponse.json<string[]>(scenarios)),

    http.post<{ scenarioId: string }, never, undefined | ErrorModel>(
      '*/admin-api/v1/scenarios/:scenarioId/run',
      ({ params: { scenarioId }, request }) => {
        if (!scenarios.includes(scenarioId)) {
          return problem(404, 'Not Found', 'Scenario not found');
        }

        const rawDelay = new URL(request.url).searchParams.get('delay_s');
        if (rawDelay !== null) {
          const delay = Number(rawDelay);
          if (!Number.isInteger(delay) || delay < 0 || delay > 5) {
            return problem(422, 'Unprocessable Entity', 'delay_s must be between 0 and 5');
          }
        }

        return new HttpResponse(null, { status: 202 });
      }
    ),

    http.post<never, CleanupDataInputBody, DataCleanupOutputBody | ErrorModel>(
      '*/admin-api/v1/data/cleanup',
      async ({ request }) => {
        const rawBody: unknown = await request.json().catch(() => null);
        if (!rawBody || typeof rawBody !== 'object' || Array.isArray(rawBody)) {
          return problem(400, 'Bad Request', 'Invalid request body');
        }

        const { from: rawFrom, to: rawTo } = rawBody as Record<string, unknown>;
        if (
          (rawFrom !== undefined && typeof rawFrom !== 'string') ||
          (rawTo !== undefined && typeof rawTo !== 'string')
        ) {
          return problem(422, 'Unprocessable Entity', 'from and to must be RFC3339 timestamps');
        }

        const from = rawFrom !== undefined ? dayjs.utc(rawFrom) : null;
        const to = rawTo !== undefined ? dayjs.utc(rawTo) : null;

        if ((from && !from.isValid()) || (to && !to.isValid())) {
          return problem(422, 'Unprocessable Entity', 'Invalid timestamp format');
        }

        if (from && to && !from.isBefore(to)) {
          return problem(422, 'Unprocessable Entity', 'cleanup period start must be before end');
        }

        return HttpResponse.json<DataCleanupOutputBody>(DEFAULT_CLEANUP_RESULT);
      }
    ),

    http.post<never, never, DataCleanupOutputBody | ErrorModel>('*/admin-api/v1/data/reset', () =>
      HttpResponse.json<DataCleanupOutputBody>(DEFAULT_RESET_RESULT)
    ),
  ];
}

export function problem(status: number, title: string, detail: string) {
  return HttpResponse.json<ErrorModel>(
    { type: 'about:blank', title, status, detail },
    { status, headers: { 'Content-Type': 'application/problem+json' } }
  );
}
