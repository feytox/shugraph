// @vitest-environment-options {"url": "https://pr-77.shugraph.example/admin/"}
import { fireEvent, screen } from '@testing-library/react';
import { http, HttpResponse } from 'msw';
import { expect, it } from 'vitest';
import { currentUser } from '@/mocks/currentUser';
import { server } from '@/mocks/server';
import { renderScreen } from '@/test/renderScreen';

const stageLogoutUrl =
  'https://auth.shugraph.example/logout?rd=https%3A%2F%2Fpr-77.shugraph.example%2F';

it('показывает в шапке имя, ссылку в рабочее место аналитика и выход через Authelia', async () => {
  renderScreen();
  fireEvent.click(await screen.findByRole('button', { name: currentUser.name }));

  expect(await screen.findByRole('menuitem', { name: 'Рабочее место аналитика' })).toHaveAttribute(
    'href',
    '/'
  );
  expect(await screen.findByRole('menuitem', { name: 'Выйти' })).toHaveAttribute(
    'href',
    stageLogoutUrl
  );
});

it('оставляет рабочее место аналитика и выход, если не удалось узнать пользователя', async () => {
  server.use(http.get('*/api/v1/whoami', () => new HttpResponse(null, { status: 500 })));
  renderScreen();

  expect(await screen.findByRole('link', { name: 'Выйти' })).toHaveAttribute(
    'href',
    stageLogoutUrl
  );
  expect(screen.getByRole('link', { name: 'Рабочее место аналитика' })).toHaveAttribute(
    'href',
    '/'
  );
});
