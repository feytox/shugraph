import { fireEvent, screen, within } from '@testing-library/react';
import { http, HttpResponse } from 'msw';
import { expect, it } from 'vitest';
import { DEFAULT_SCENARIOS, problem } from '@/mocks/handlers';
import { server } from '@/mocks/server';
import { renderScreen, waitForScreen } from '@/test/renderScreen';

async function openReadyScreen() {
  renderScreen();
  await waitForScreen(() =>
    expect(screen.getByRole('list', { name: 'Список сценариев' })).toBeVisible()
  );
}

function getScenarioRow(scenarioId: string) {
  const list = screen.getByRole('list', { name: 'Список сценариев' });
  const row = within(list)
    .getAllByRole('listitem')
    .find((item) => within(item).queryByText(scenarioId));
  if (!row) {
    throw new Error(`Scenario row not found: ${scenarioId}`);
  }
  return row;
}

function expectNotificationTone(text: string, color: 'green' | 'red') {
  const notification = screen.getByText(text).closest('[role="alert"]');
  expect(notification).not.toBeNull();
  expect(notification).toBeVisible();
  expect(notification!.getAttribute('style') ?? '').toContain(`var(--mantine-color-${color}-`);
}

it('показывает список сценариев, задержку по умолчанию 1 и ссылку в рабочее место аналитика', async () => {
  await openReadyScreen();

  const analystLink = screen.getByRole('link', { name: 'Рабочее место аналитика' });
  expect(analystLink).toHaveAttribute('href', '/');

  const delayInput = screen.getByLabelText('Задержка между событиями (сек)');
  expect(delayInput).toHaveValue('1');

  const list = screen.getByRole('list', { name: 'Список сценариев' });
  const rows = within(list).getAllByRole('listitem');
  expect(rows).toHaveLength(DEFAULT_SCENARIOS.length);

  for (const scenarioId of DEFAULT_SCENARIOS) {
    const row = getScenarioRow(scenarioId);
    expect(within(row).getByText(scenarioId)).toBeVisible();
    expect(within(row).getByRole('button', { name: 'Запустить' })).toBeEnabled();
  }
});

it('запускает сценарий с задержкой по умолчанию delay_s=1', async () => {
  const calls: Array<{ scenarioId: string; delay: string | null }> = [];
  server.use(
    http.post('*/admin-api/v1/scenarios/:scenarioId/run', ({ params, request }) => {
      calls.push({
        scenarioId: String(params.scenarioId),
        delay: new URL(request.url).searchParams.get('delay_s'),
      });
      return new HttpResponse(null, { status: 202 });
    })
  );

  await openReadyScreen();

  const row = getScenarioRow('device_farm');
  fireEvent.click(within(row).getByRole('button', { name: 'Запустить' }));

  await waitForScreen(() => expectNotificationTone('Сценарий device_farm запущен', 'green'));
  expect(calls).toEqual([{ scenarioId: 'device_farm', delay: '1' }]);
});

it('запускает сценарий с выбранной задержкой delay_s=0 и ограничивает максимум до 5', async () => {
  const calls: Array<{ scenarioId: string; delay: string | null }> = [];
  server.use(
    http.post('*/admin-api/v1/scenarios/:scenarioId/run', ({ params, request }) => {
      calls.push({
        scenarioId: String(params.scenarioId),
        delay: new URL(request.url).searchParams.get('delay_s'),
      });
      return new HttpResponse(null, { status: 202 });
    })
  );

  await openReadyScreen();

  const delayInput = screen.getByLabelText('Задержка между событиями (сек)');
  fireEvent.change(delayInput, { target: { value: '0' } });
  expect(delayInput).toHaveValue('0');

  fireEvent.click(within(getScenarioRow('device_farm')).getByRole('button', { name: 'Запустить' }));
  await waitForScreen(() => expectNotificationTone('Сценарий device_farm запущен', 'green'));

  fireEvent.change(delayInput, { target: { value: '9' } });
  expect(screen.getByText('Укажите задержку от 0 до 5 секунд')).toBeVisible();
  expect(within(getScenarioRow('ring')).getByRole('button', { name: 'Запустить' })).toBeDisabled();

  fireEvent.blur(delayInput);
  expect(delayInput).toHaveValue('5');

  fireEvent.click(within(getScenarioRow('ring')).getByRole('button', { name: 'Запустить' }));
  await waitForScreen(() => expectNotificationTone('Сценарий ring запущен', 'green'));

  expect(calls).toEqual([
    { scenarioId: 'device_farm', delay: '0' },
    { scenarioId: 'ring', delay: '5' },
  ]);
});

it('переводит нажатую кнопку в состояние загрузки и не отправляет повторный запрос пока он идёт', async () => {
  let requests = 0;
  let resolveRun!: () => void;
  server.use(
    http.post('*/admin-api/v1/scenarios/:scenarioId/run', async ({ params }) => {
      if (params.scenarioId === 'device_farm') {
        requests++;
        await new Promise<void>((resolve) => {
          resolveRun = resolve;
        });
      }
      return new HttpResponse(null, { status: 202 });
    })
  );

  await openReadyScreen();

  const targetButton = within(getScenarioRow('device_farm')).getByRole('button', {
    name: 'Запустить',
  });
  const otherButton = within(getScenarioRow('ring')).getByRole('button', {
    name: 'Запустить',
  });

  fireEvent.click(targetButton);

  await waitForScreen(() => expect(targetButton).toHaveAttribute('data-loading', 'true'));
  expect(targetButton).toBeDisabled();
  expect(otherButton).toBeEnabled();

  fireEvent.click(targetButton);
  expect(requests).toBe(1);

  resolveRun();

  await waitForScreen(() => expectNotificationTone('Сценарий device_farm запущен', 'green'));
  expect(targetButton).not.toHaveAttribute('data-loading');
  expect(targetButton).toBeEnabled();
});

it('показывает красное уведомление с detail при ошибке запуска сценария', async () => {
  server.use(
    http.post('*/admin-api/v1/scenarios/:scenarioId/run', () =>
      problem(404, 'Not Found', 'Scenario not found')
    )
  );

  await openReadyScreen();

  const row = getScenarioRow('device_farm');
  fireEvent.click(within(row).getByRole('button', { name: 'Запустить' }));

  await waitForScreen(() => expectNotificationTone('Scenario not found', 'red'));
});

it('показывает запасное красное уведомление если ответ ошибки без detail', async () => {
  server.use(
    http.post(
      '*/admin-api/v1/scenarios/:scenarioId/run',
      () => new HttpResponse(null, { status: 502 })
    )
  );

  await openReadyScreen();

  const row = getScenarioRow('device_farm');
  fireEvent.click(within(row).getByRole('button', { name: 'Запустить' }));

  await waitForScreen(() => expectNotificationTone('Не удалось запустить сценарий', 'red'));
});

it('показывает запасное сообщение при ошибке сети во время запуска сценария', async () => {
  server.use(http.post('*/admin-api/v1/scenarios/:scenarioId/run', () => HttpResponse.error()));

  await openReadyScreen();

  const row = getScenarioRow('device_farm');
  fireEvent.click(within(row).getByRole('button', { name: 'Запустить' }));

  await waitForScreen(() => expectNotificationTone('Не удалось запустить сценарий', 'red'));
});

it('блокирует запуск при очищенной задержке и разблокирует после ввода числа', async () => {
  await openReadyScreen();

  const delayInput = screen.getByLabelText('Задержка между событиями (сек)');
  const button = within(getScenarioRow('device_farm')).getByRole('button', { name: 'Запустить' });

  fireEvent.change(delayInput, { target: { value: '' } });

  expect(screen.getByText('Укажите задержку от 0 до 5 секунд')).toBeVisible();
  expect(button).toBeDisabled();

  fireEvent.change(delayInput, { target: { value: '3' } });
  expect(button).toBeEnabled();
});

it('показывает текст при пустом списке сценариев', async () => {
  server.use(http.get('*/admin-api/v1/scenarios', () => HttpResponse.json([])));

  renderScreen();

  await waitForScreen(() => expect(screen.getByText('Список сценариев пуст')).toBeVisible());
});

it('показывает сообщение об ошибке загрузки списка и позволяет повторить запрос', async () => {
  let fail = true;
  server.use(
    http.get('*/admin-api/v1/scenarios', () =>
      fail ? new HttpResponse(null, { status: 500 }) : HttpResponse.json(['device_farm'])
    )
  );

  renderScreen();

  await waitForScreen(() =>
    expect(screen.getByRole('alert')).toHaveTextContent('Не удалось загрузить список сценариев')
  );

  fail = false;
  fireEvent.click(
    screen.getByRole('button', { name: 'Повторить: Не удалось загрузить список сценариев' })
  );

  await waitForScreen(() =>
    expect(screen.getByRole('list', { name: 'Список сценариев' })).toBeVisible()
  );
  expect(screen.getByText('device_farm')).toBeVisible();
});
