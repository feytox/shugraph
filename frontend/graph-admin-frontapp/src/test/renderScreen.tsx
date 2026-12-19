import { MantineProvider } from '@mantine/core';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, type RenderResult } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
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
