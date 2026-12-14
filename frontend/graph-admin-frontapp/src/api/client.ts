import createClient from 'openapi-fetch';
import type { components, paths } from './v1';

const getBaseUrl = () => {
  if (typeof window !== 'undefined' && window.location?.origin) {
    return window.location.origin;
  }
  return 'http://localhost:8081';
};

export const apiClient = createClient<paths>({
  baseUrl: getBaseUrl(),
  fetch: (...args: Parameters<typeof globalThis.fetch>) => globalThis.fetch(...args),
});

export type CleanupDataInputBody = components['schemas']['CleanupDataInputBody'];
export type DataCleanupOutputBody = components['schemas']['DataCleanupOutputBody'];
export type ErrorModel = components['schemas']['ErrorModel'];
