import { fireEvent, screen } from '@testing-library/react';
import { http, HttpResponse } from 'msw';
import { beforeEach, expect, it } from 'vitest';
import type { CurrentUser, GroupListResponse } from '@/api/client';
import { logoutUrl } from '@/features/app-header/logoutUrl';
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

function signInAs(user: CurrentUser) {
  server.use(http.get('*/api/v1/whoami', () => HttpResponse.json<CurrentUser>(user)));
}

async function openUserMenu(name: string) {
  fireEvent.click(await screen.findByRole('button', { name }));
  return screen.findByRole('menuitem', { name: 'Выйти' });
}

it('показывает админу имя, ссылку на админку и выход через Authelia', async () => {
  renderScreen();
  const logout = await openUserMenu(currentUser.name);

  expect(logout).toHaveAttribute('href', logoutUrl(window.location));
  expect(await screen.findByRole('menuitem', { name: 'Админка' })).toHaveAttribute(
    'href',
    '/admin/'
  );
});

it('не показывает аналитику ссылку на админку', async () => {
  signInAs({ ...currentUser, groups: ['analysts'] });
  renderScreen();
  await openUserMenu(currentUser.name);

  expect(screen.queryByText('Админка')).not.toBeInTheDocument();
});

it('оставляет выход и рабочее место, если не удалось узнать пользователя', async () => {
  server.use(http.get('*/api/v1/whoami', () => new HttpResponse(null, { status: 500 })));
  renderScreen();

  expect(await screen.findByRole('link', { name: 'Выйти' })).toHaveAttribute(
    'href',
    logoutUrl(window.location)
  );
  expect(await screen.findByText(/Подозрительных групп пока нет/)).toBeVisible();
});
