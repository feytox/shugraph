// @vitest-environment-options {"url": "https://pr-77.shugraph.example/"}
import { act, fireEvent, screen } from '@testing-library/react';
import { focusManager } from '@tanstack/react-query';
import type { CurrentUser } from '@shugraph/app-header';
import { http, HttpResponse } from 'msw';
import { beforeEach, expect, it } from 'vitest';
import type { GroupListResponse } from '@/api/client';
import { currentUser } from '@/mocks/currentUser';
import { server } from '@/mocks/server';
import { renderScreen } from '@/test/renderScreen';

const stageLogoutUrl =
  'https://auth.shugraph.example/logout?rd=https%3A%2F%2Fpr-77.shugraph.example%2F';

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

async function returnToTab() {
  await act(async () => {
    focusManager.setFocused(false);
    focusManager.setFocused(true);
  });
}

it('показывает админу имя, ссылку на админку и выход через Authelia', async () => {
  renderScreen();
  const logout = await openUserMenu(currentUser.name);

  expect(logout).toHaveAttribute('href', stageLogoutUrl);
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
    stageLogoutUrl
  );
  expect(screen.queryByRole('link', { name: 'Админка' })).not.toBeInTheDocument();
  expect(await screen.findByText(/Подозрительных групп пока нет/)).toBeVisible();
});

it('сверяет пользователя с сервером при возврате во вкладку', async () => {
  renderScreen();
  await screen.findByRole('button', { name: currentUser.name });

  signInAs({ ...currentUser, name: 'Борис', groups: ['analysts'] });
  await returnToTab();
  await openUserMenu('Борис');

  expect(screen.queryByRole('button', { name: currentUser.name })).not.toBeInTheDocument();
  expect(screen.queryByText('Админка')).not.toBeInTheDocument();
});

it('показывает только выход, если после возврата во вкладку не удалось узнать пользователя', async () => {
  renderScreen();
  await screen.findByRole('button', { name: currentUser.name });

  server.use(http.get('*/api/v1/whoami', () => new HttpResponse(null, { status: 401 })));
  await returnToTab();

  expect(await screen.findByRole('link', { name: 'Выйти' })).toHaveAttribute(
    'href',
    stageLogoutUrl
  );
  expect(screen.queryByRole('button', { name: currentUser.name })).not.toBeInTheDocument();
  expect(screen.queryByRole('link', { name: 'Админка' })).not.toBeInTheDocument();
});
