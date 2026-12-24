import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import { http, HttpResponse } from 'msw';
import { expect, it } from 'vitest';
import { DEFAULT_RESET_RESULT, DEFAULT_SCENARIOS, problem } from '@/mocks/handlers';
import { server } from '@/mocks/server';
import { renderScreen } from '@/test/renderScreen';

const operationInProgressDetail = 'Дождитесь окончания текущего сценария или очистки';

async function openReadyScreen() {
  renderScreen();
  const list = await screen.findByRole('list', { name: 'Список сценариев' });
  expect(list).toBeVisible();
  return list;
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

function spyRunRequests() {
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
  return calls;
}

function expectNotificationTone(text: string, color: 'green' | 'red') {
  const notification = screen.getByText(text).closest('[role="alert"]');
  expect(notification).not.toBeNull();
  expect(notification).toBeVisible();
  expect(notification!.getAttribute('style') ?? '').toContain(`var(--mantine-color-${color}-`);
}

it('показывает список сценариев и задержку по умолчанию 1', async () => {
  const list = await openReadyScreen();

  const delayInput = screen.getByLabelText('Задержка между событиями (сек)');
  expect(delayInput).toHaveValue('1');

  const rows = within(list).getAllByRole('listitem');
  expect(rows).toHaveLength(DEFAULT_SCENARIOS.length);

  for (const scenarioId of DEFAULT_SCENARIOS) {
    const row = getScenarioRow(scenarioId);
    expect(within(row).getByText(scenarioId)).toBeVisible();
    expect(within(row).getByRole('button', { name: 'Запустить' })).toBeEnabled();
  }
});

it('на локальном хосте без Authelia оставляет ссылку в рабочее место аналитика без выхода', async () => {
  server.use(http.get('*/api/v1/whoami', () => new HttpResponse(null, { status: 401 })));
  renderScreen();

  expect(await screen.findByRole('link', { name: 'Рабочее место аналитика' })).toHaveAttribute(
    'href',
    '/'
  );
  expect(screen.queryByText('Выйти')).not.toBeInTheDocument();
});

it('запускает сценарий с задержкой по умолчанию delay_s=1', async () => {
  const calls = spyRunRequests();

  await openReadyScreen();

  const row = getScenarioRow('device_farm');
  fireEvent.click(within(row).getByRole('button', { name: 'Запустить' }));

  await waitFor(() => expectNotificationTone('Сценарий device_farm запущен', 'green'));
  expect(calls).toEqual([{ scenarioId: 'device_farm', delay: '1' }]);
});

it('запускает сценарий с выбранной задержкой delay_s=0 и ограничивает максимум до 5', async () => {
  const calls = spyRunRequests();

  await openReadyScreen();

  const delayInput = screen.getByLabelText('Задержка между событиями (сек)');
  fireEvent.change(delayInput, { target: { value: '0' } });
  expect(delayInput).toHaveValue('0');

  fireEvent.click(within(getScenarioRow('device_farm')).getByRole('button', { name: 'Запустить' }));
  await waitFor(() => expectNotificationTone('Сценарий device_farm запущен', 'green'));

  fireEvent.change(delayInput, { target: { value: '9' } });
  expect(screen.getByText('Укажите задержку от 0 до 5 секунд')).toBeVisible();
  expect(within(getScenarioRow('ring')).getByRole('button', { name: 'Запустить' })).toBeDisabled();

  fireEvent.blur(delayInput);
  expect(delayInput).toHaveValue('5');

  fireEvent.click(within(getScenarioRow('ring')).getByRole('button', { name: 'Запустить' }));
  await waitFor(() => expectNotificationTone('Сценарий ring запущен', 'green'));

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

  // Two synchronous clicks before re-render + one click while loading must trigger only a single POST.
  fireEvent.click(targetButton);
  fireEvent.click(targetButton);

  await waitFor(() => expect(targetButton).toHaveAttribute('data-loading', 'true'));
  expect(targetButton).toBeDisabled();
  expect(otherButton).toBeEnabled();

  fireEvent.click(targetButton);
  expect(requests).toBe(1);

  resolveRun();

  await waitFor(() => expectNotificationTone('Сценарий device_farm запущен', 'green'));
  await waitFor(() => {
    expect(targetButton).not.toHaveAttribute('data-loading');
    expect(targetButton).toBeEnabled();
  });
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

  await waitFor(() => expectNotificationTone('Scenario not found', 'red'));
});

it('показывает красное уведомление при 409 конфликте запуска сценария', async () => {
  server.use(
    http.post('*/admin-api/v1/scenarios/:scenarioId/run', () =>
      problem(409, 'Conflict', 'Дождитесь окончания текущего сценария или очистки')
    )
  );

  await openReadyScreen();

  const row = getScenarioRow('shared_address');
  fireEvent.click(within(row).getByRole('button', { name: 'Запустить' }));

  await waitFor(() =>
    expectNotificationTone('Дождитесь окончания текущего сценария или очистки', 'red')
  );
});

it.each([
  {
    outcome: 'успешный сброс',
    resetResponse: () => HttpResponse.json(DEFAULT_RESET_RESULT),
    expectedText: 'Удалено: 5 групп, 42 события',
    expectedColor: 'green' as const,
  },
  {
    outcome: '409 на сброс',
    resetResponse: () => problem(409, 'Conflict', operationInProgressDetail),
    expectedText: operationInProgressDetail,
    expectedColor: 'red' as const,
  },
])(
  'сразу показывает $outcome после многих нажатий на запуск разных сценариев',
  async ({ resetResponse, expectedText, expectedColor }) => {
    const runClicks = 15;
    const calls = spyRunRequests();
    server.use(http.post('*/admin-api/v1/data/reset', resetResponse));

    await openReadyScreen();

    for (let click = 0; click < runClicks; click++) {
      const scenarioId = DEFAULT_SCENARIOS[click % DEFAULT_SCENARIOS.length]!;
      const button = within(getScenarioRow(scenarioId)).getByRole('button', { name: 'Запустить' });
      await waitFor(() => expect(button).toBeEnabled());
      fireEvent.click(button);
      await waitFor(() => expect(calls).toHaveLength(click + 1));
    }

    fireEvent.click(screen.getByRole('button', { name: 'Сбросить данные расследований' }));
    const dialog = await screen.findByRole('dialog');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Сбросить' }));

    await waitFor(() => expectNotificationTone(expectedText, expectedColor));
    await waitFor(() => expect(screen.getAllByRole('alert')).toHaveLength(2));
  }
);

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

  await waitFor(() => expectNotificationTone('Не удалось запустить сценарий', 'red'));
});

it('показывает запасное сообщение при ошибке сети во время запуска сценария', async () => {
  server.use(http.post('*/admin-api/v1/scenarios/:scenarioId/run', () => HttpResponse.error()));

  await openReadyScreen();

  const row = getScenarioRow('device_farm');
  fireEvent.click(within(row).getByRole('button', { name: 'Запустить' }));

  await waitFor(() => expectNotificationTone('Не удалось запустить сценарий', 'red'));
});

it('блокирует запуск при очищенной задержке и разблокирует после ввода числа', async () => {
  await openReadyScreen();

  const delayInput = screen.getByLabelText('Задержка между событиями (сек)');
  const button = within(getScenarioRow('device_farm')).getByRole('button', { name: 'Запустить' });

  expect(screen.getByText('От 0 до 5')).toBeVisible();

  fireEvent.change(delayInput, { target: { value: '' } });

  expect(screen.queryByText('От 0 до 5')).not.toBeInTheDocument();
  expect(screen.getByText('Укажите задержку от 0 до 5 секунд')).toBeVisible();
  expect(button).toBeDisabled();

  fireEvent.change(delayInput, { target: { value: '3' } });
  expect(screen.getByText('От 0 до 5')).toBeVisible();
  expect(screen.queryByText('Укажите задержку от 0 до 5 секунд')).not.toBeInTheDocument();
  expect(button).toBeEnabled();
});

it('показывает текст при пустом списке сценариев', async () => {
  server.use(http.get('*/admin-api/v1/scenarios', () => HttpResponse.json([])));

  renderScreen();

  expect(await screen.findByText('Список сценариев пуст')).toBeVisible();
});

it('показывает сообщение об ошибке загрузки списка и позволяет повторить запрос', async () => {
  let fail = true;
  server.use(
    http.get('*/admin-api/v1/scenarios', () =>
      fail ? new HttpResponse(null, { status: 500 }) : HttpResponse.json(['device_farm'])
    )
  );

  renderScreen();

  expect(await screen.findByRole('alert')).toHaveTextContent(
    'Не удалось загрузить список сценариев'
  );

  fail = false;
  fireEvent.click(
    screen.getByRole('button', { name: 'Повторить: Не удалось загрузить список сценариев' })
  );

  expect(await screen.findByRole('list', { name: 'Список сценариев' })).toBeVisible();
  expect(screen.getByText('device_farm')).toBeVisible();
});
