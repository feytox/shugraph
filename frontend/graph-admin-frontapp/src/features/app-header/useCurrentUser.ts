import { useQuery } from '@tanstack/react-query';
import { graphApiClient } from '@/api/client';

export function useCurrentUser() {
  return useQuery({
    queryKey: ['current-user'],
    queryFn: async ({ signal }) => {
      const { data } = await graphApiClient.GET('/api/v1/whoami', { signal });
      if (!data) throw new Error('Не удалось узнать пользователя');
      return data;
    },
    staleTime: Infinity,
  });
}
