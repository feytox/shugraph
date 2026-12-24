import { useMutation } from '@tanstack/react-query';
import { useRef } from 'react';
import {
  apiClient,
  type CleanupDataInputBody,
  type DataCleanupOutputBody,
  type ErrorModel,
} from '@/api/client';
import { formatDeletedSummary } from '@/features/data-cleanup/period';
import { createReplacingNotifier } from '@/shared/createReplacingNotifier';

const cleanupErrorFallback = 'Не удалось очистить данные';
const resetErrorFallback = 'Не удалось сбросить данные расследований';

const showCleanupNotification = createReplacingNotifier();

type ApiResult = {
  data?: DataCleanupOutputBody;
  error?: ErrorModel;
  response: Response;
};

function getErrorDetail(error: ErrorModel | undefined, fallback: string): string {
  return error && typeof error.detail === 'string' && error.detail.trim() ? error.detail : fallback;
}

function useDataCleanupMutation<TVariables>(
  request: (variables: TVariables) => Promise<ApiResult>,
  fallbackError: string,
  onSettled?: () => void
) {
  const inFlightRef = useRef(false);

  const mutation = useMutation({
    mutationFn: async (variables: TVariables): Promise<DataCleanupOutputBody> => {
      const { data, error, response } = await request(variables).catch(() => {
        throw new Error(fallbackError);
      });

      if (!response.ok || !data) {
        throw new Error(getErrorDetail(error, fallbackError));
      }

      return data;
    },
    onSuccess: (data) => {
      showCleanupNotification({
        color: 'green',
        message: formatDeletedSummary(data),
      });
    },
    onError: (error) => {
      showCleanupNotification({
        color: 'red',
        message: error.message || fallbackError,
      });
    },
    onSettled: () => {
      inFlightRef.current = false;
      onSettled?.();
    },
  });

  return {
    pending: mutation.isPending,
    execute(variables: TVariables) {
      if (inFlightRef.current || mutation.isPending) {
        return;
      }
      inFlightRef.current = true;
      mutation.mutate(variables);
    },
  };
}

export function useCleanupData(onSettled?: () => void) {
  return useDataCleanupMutation(
    (body: CleanupDataInputBody) => apiClient.POST('/admin-api/v1/data/cleanup', { body }),
    cleanupErrorFallback,
    onSettled
  );
}

export function useResetData(onSettled?: () => void) {
  const { pending, execute } = useDataCleanupMutation(
    () => apiClient.POST('/admin-api/v1/data/reset'),
    resetErrorFallback,
    onSettled
  );

  return {
    pending,
    execute: () => execute(undefined),
  };
}
