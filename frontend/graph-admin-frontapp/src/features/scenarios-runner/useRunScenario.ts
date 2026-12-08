import { notifications } from '@mantine/notifications';
import { useMutation, useMutationState, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/api/client';

const runErrorFallback = 'Не удалось запустить сценарий';

export function useRunScenario(scenarioId: string) {
  const queryClient = useQueryClient();
  const mutationKey = ['run-scenario', scenarioId] as const;

  const latestStatus = useMutationState({
    filters: { mutationKey, exact: true },
    select: ({ state }) => state.status,
  }).at(-1);

  const pending = latestStatus === 'pending';

  const mutation = useMutation({
    mutationKey,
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
  });

  return {
    pending,
    run(delaySeconds: number) {
      if (!queryClient.isMutating({ mutationKey, exact: true })) {
        mutation.mutate(delaySeconds);
      }
    },
  };
}
