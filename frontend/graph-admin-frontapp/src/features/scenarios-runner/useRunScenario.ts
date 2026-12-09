import { notifications } from '@mantine/notifications';
import { useMutation } from '@tanstack/react-query';
import { useRef } from 'react';
import { apiClient } from '@/api/client';

const runErrorFallback = 'Не удалось запустить сценарий';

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
      notifications.show({
        color: 'green',
        message: `Сценарий ${scenarioId} запущен`,
      });
    },
    onError: (error) => {
      notifications.show({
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
