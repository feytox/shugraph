import { MantineProvider } from '@mantine/core';
import { act, render, type RenderResult } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter } from 'react-router';
import { vi } from 'vitest';
import { App } from '@/App';
import { theme } from '@/theme';

export function renderScreen(url = '/'): RenderResult {
  return render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <MemoryRouter initialEntries={[url]}>
        <MantineProvider theme={theme} env="test">
          <App />
        </MantineProvider>
      </MemoryRouter>
    </QueryClientProvider>
  );
}

export async function advance(milliseconds: number) {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(milliseconds);
  });
}

export async function waitForScreen(assertion: () => void) {
  await act(async () => {
    await vi.waitFor(assertion);
  });
}
