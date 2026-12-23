import { useMutation } from '@tanstack/react-query';
import { useRef } from 'react';
import { apiClient } from '@/api/client';
import { createReplacingNotifier } from '@/shared/createReplacingNotifier';

const runErrorFallback = 'Не удалось запустить сценарий';

const showRunNotification = createReplacingNotifier();

export function useRunScenario(scenarioId: string) {
  const inFlightRef = useRef(false);

  const mutation = useMutation({
    mutationFn: async (delaySeconds: number) => {
      const { error, response } = await apiClient
        .POST('/admin-api/v1/scenarios/{scenario_id}/run', {
          params: {
            path: { scenario_id: scenarioId },
            query: { delay_s: delaySeconds },
          },
        })
        .catch(() => {
          throw new Error(runErrorFallback);
        });

      if (!response.ok) {
        const detail =
          error && typeof error.detail === 'string' && error.detail.trim()
            ? error.detail
            : runErrorFallback;
        throw new Error(detail);
      }
    },
    onSuccess: () => {
      showRunNotification({
        color: 'green',
        message: `Сценарий ${scenarioId} запущен`,
      });
    },
    onError: (error) => {
      showRunNotification({
        color: 'red',
        message: error.message || runErrorFallback,
      });
    },
    onSettled: () => {
      inFlightRef.current = false;
    },
  });

  return {
    pending: mutation.isPending,
    run(delaySeconds: number) {
      if (inFlightRef.current || mutation.isPending) {
        return;
      }
      inFlightRef.current = true;
      mutation.mutate(delaySeconds);
    },
  };
}
