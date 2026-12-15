import createClient from 'openapi-fetch';
import type { components as GraphApiComponents, paths as GraphApiPaths } from './graph-api-v1';
import type { components, paths } from './v1';

const getBaseUrl = () => {
  if (typeof window !== 'undefined' && window.location?.origin) {
    return window.location.origin;
  }
  return 'http://localhost:8081';
};

const clientOptions = {
  baseUrl: getBaseUrl(),
  fetch: (...args: Parameters<typeof globalThis.fetch>) => globalThis.fetch(...args),
};

export const apiClient = createClient<paths>(clientOptions);
export const graphApiClient = createClient<GraphApiPaths>(clientOptions);

export type ErrorModel = components['schemas']['ErrorModel'];
export type CurrentUser = GraphApiComponents['schemas']['UserOutputBody'];
