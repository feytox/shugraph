import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/api/client';

export const scenariosListKey = ['scenarios'] as const;

export function useScenarios() {
  return useQuery({
    queryKey: scenariosListKey,
    queryFn: async ({ signal }) => {
      const { data, response } = await apiClient.GET('/admin-api/v1/scenarios', { signal });
      if (!response.ok || !data) {
        throw new Error('Не удалось загрузить список сценариев');
      }
      return data;
    },
    retry: false,
  });
}
