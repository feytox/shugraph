import { useQuery } from '@tanstack/react-query';
import type { components, paths } from '@shugraph/graph-api';
import createClient from 'openapi-fetch';

export type CurrentUser = components['schemas']['UserOutputBody'];

const graphApiClient = createClient<paths>({
  baseUrl: window.location.origin,
  fetch: (...args: Parameters<typeof globalThis.fetch>) => globalThis.fetch(...args),
});

export function useCurrentUser() {
  return useQuery({
    queryKey: ['current-user'],
    queryFn: async ({ signal }) => {
      const { data } = await graphApiClient.GET('/api/v1/whoami', { signal });
      if (!data) throw new Error('Не удалось узнать пользователя');
      return data;
    },
    staleTime: Infinity,
    refetchOnWindowFocus: 'always',
  });
}
