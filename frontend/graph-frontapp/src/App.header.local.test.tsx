import { screen } from '@testing-library/react';
import type { CurrentUser } from '@shugraph/app-header';
import { http, HttpResponse } from 'msw';
import { beforeEach, expect, it } from 'vitest';
import type { GroupListResponse } from '@/api/client';
import { currentUser } from '@/mocks/currentUser';
import { server } from '@/mocks/server';
import { renderScreen } from '@/test/renderScreen';

beforeEach(() => {
  server.use(
    http.get('*/api/v1/groups', () =>
      HttpResponse.json<GroupListResponse>({ items: [], next_cursor: null })
    )
  );
});

it('на локальном хосте без Authelia показывает аналитику имя без пустого меню', async () => {
  server.use(
    http.get('*/api/v1/whoami', () =>
      HttpResponse.json<CurrentUser>({ ...currentUser, groups: ['analysts'] })
    )
  );
  renderScreen();

  expect(await screen.findByText(currentUser.name)).toBeVisible();
  expect(screen.queryByRole('button', { name: currentUser.name })).not.toBeInTheDocument();
  expect(screen.queryByText('Выйти')).not.toBeInTheDocument();
});

it('на локальном хосте без Authelia не показывает выход, если whoami отвечает 401', async () => {
  server.use(http.get('*/api/v1/whoami', () => new HttpResponse(null, { status: 401 })));
  renderScreen();

  expect(await screen.findByText(/Подозрительных групп пока нет/)).toBeVisible();
  expect(screen.queryByText('Выйти')).not.toBeInTheDocument();
});
