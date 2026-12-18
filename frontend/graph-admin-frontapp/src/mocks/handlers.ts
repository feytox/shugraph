import { http, HttpResponse } from 'msw';
import type { CurrentUser } from '@shugraph/app-header';
import type { ErrorModel } from '@/api/client';
import { currentUser } from '@/mocks/currentUser';

export const DEFAULT_SCENARIOS = [
  'device_farm',
  'shared_address',
  'fast_chain',
  'ring',
  'without_group',
];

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
  ];
}

export function problem(status: number, title: string, detail: string) {
  return HttpResponse.json<ErrorModel>(
    { type: 'about:blank', title, status, detail },
    { status, headers: { 'Content-Type': 'application/problem+json' } }
  );
}
