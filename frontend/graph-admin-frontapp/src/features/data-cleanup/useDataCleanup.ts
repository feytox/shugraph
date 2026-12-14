import { notifications } from '@mantine/notifications';
import { useMutation } from '@tanstack/react-query';
import { useRef } from 'react';
import { apiClient, type CleanupDataInputBody, type DataCleanupOutputBody } from '@/api/client';
import { formatDeletedSummary } from '@/features/data-cleanup/period';

const cleanupErrorFallback = 'Не удалось очистить данные';
const resetErrorFallback = 'Не удалось сбросить данные расследований';

function getErrorDetail(error: { detail?: unknown } | undefined, fallback: string): string {
  return error && typeof error.detail === 'string' && error.detail.trim() ? error.detail : fallback;
}

export function useCleanupData(onSettled?: () => void) {
  const inFlightRef = useRef(false);

  const mutation = useMutation({
    mutationFn: async (body: CleanupDataInputBody): Promise<DataCleanupOutputBody> => {
      const { data, error, response } = await apiClient
        .POST('/admin-api/v1/data/cleanup', { body })
        .catch(() => {
          throw new Error(cleanupErrorFallback);
        });

      if (!response.ok || !data) {
        throw new Error(getErrorDetail(error, cleanupErrorFallback));
      }

      return data;
    },
    onSuccess: (data) => {
      notifications.show({
        color: 'green',
        message: formatDeletedSummary(data),
      });
    },
    onError: (error) => {
      notifications.show({
        color: 'red',
        message: error.message || cleanupErrorFallback,
      });
    },
    onSettled: () => {
      inFlightRef.current = false;
      onSettled?.();
    },
  });

  return {
    pending: mutation.isPending,
    execute(body: CleanupDataInputBody) {
      if (inFlightRef.current || mutation.isPending) {
        return;
      }
      inFlightRef.current = true;
      mutation.mutate(body);
    },
  };
}

export function useResetData(onSettled?: () => void) {
  const inFlightRef = useRef(false);

  const mutation = useMutation({
    mutationFn: async (): Promise<DataCleanupOutputBody> => {
      const { data, error, response } = await apiClient
        .POST('/admin-api/v1/data/reset')
        .catch(() => {
          throw new Error(resetErrorFallback);
        });

      if (!response.ok || !data) {
        throw new Error(getErrorDetail(error, resetErrorFallback));
      }

      return data;
    },
    onSuccess: (data) => {
      notifications.show({
        color: 'green',
        message: formatDeletedSummary(data),
      });
    },
    onError: (error) => {
      notifications.show({
        color: 'red',
        message: error.message || resetErrorFallback,
      });
    },
    onSettled: () => {
      inFlightRef.current = false;
      onSettled?.();
    },
  });

  return {
    pending: mutation.isPending,
    execute() {
      if (inFlightRef.current || mutation.isPending) {
        return;
      }
      inFlightRef.current = true;
      mutation.mutate();
    },
  };
}
