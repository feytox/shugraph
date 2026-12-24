import { notifications } from '@mantine/notifications';
import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import dayjs from 'dayjs';
import utc from 'dayjs/plugin/utc';
import { http, HttpResponse } from 'msw';
import { describe, expect, it } from 'vitest';
import type { CleanupDataInputBody, DataCleanupOutputBody } from '@/api/client';
import { problem } from '@/mocks/handlers';
import { server } from '@/mocks/server';
import { renderScreen } from '@/test/renderScreen';

dayjs.extend(utc);

function expectNotificationTone(text: string, color: 'green' | 'red') {
  const notification = screen.getByText(text).closest('[role="alert"]');
  expect(notification).not.toBeNull();
  expect(notification).toBeVisible();
  expect(notification!.getAttribute('style') ?? '').toContain(`var(--mantine-color-${color}-`);
}

async function pickDateTime(field: 'from' | 'to', day: number, hours: string, minutes: string) {
  const label = field === 'from' ? 'Начало периода (UTC)' : 'Конец периода (UTC)';
  const hoursLabel = field === 'from' ? 'Часы начала' : 'Часы конца';
  const minutesLabel = field === 'from' ? 'Минуты начала' : 'Минуты конца';
  const submitLabel = field === 'from' ? 'Применить начало периода' : 'Применить конец периода';

  fireEvent.click(screen.getByLabelText(label));

  const hoursInput = await screen.findByLabelText(hoursLabel);
  await waitFor(() => expect(hoursInput).toBeVisible());
  const dropdown = hoursInput.closest('[data-dates-dropdown="true"]') as HTMLElement;
  expect(dropdown).not.toBeNull();

  const dayButton = within(dropdown)
    .getAllByRole('button')
    .find(
      (button) => button.textContent?.trim() === String(day) && !button.hasAttribute('data-outside')
    );
  if (!dayButton) {
    throw new Error(`Day button not found for day ${day}`);
  }

  fireEvent.click(dayButton);
  fireEvent.change(hoursInput, { target: { value: hours } });
  fireEvent.change(within(dropdown).getByLabelText(minutesLabel), { target: { value: minutes } });
  fireEvent.click(within(dropdown).getByRole('button', { name: submitLabel }));
  await waitFor(() => expect(hoursInput).not.toBeVisible());
}

function currentMonthIso(day: number, hours: string, minutes: string) {
  const prefix = dayjs.utc().format('YYYY-MM');
  const dd = String(day).padStart(2, '0');
  return `${prefix}-${dd}T${hours}:${minutes}:00.000Z`;
}

function currentMonthDisplay(day: number, hours: string, minutes: string) {
  const suffix = dayjs.utc().format('MM.YYYY');
  const dd = String(day).padStart(2, '0');
  return `${dd}.${suffix} ${hours}:${minutes}`;
}

describe('DataCleanup', { timeout: 15_000 }, () => {
  it('отключает очистку при пустых полях, валидирует from >= to и разблокирует при «Весь период»', async () => {
    renderScreen();

    const fromInput = screen.getByLabelText('Начало периода (UTC)');
    const toInput = screen.getByLabelText('Конец периода (UTC)');
    const allPeriodSwitch = screen.getByLabelText('Весь период');
    const cleanupButton = screen.getByRole('button', { name: 'Очистить БД' });
    const resetButton = screen.getByRole('button', { name: 'Сбросить данные расследований' });

    expect(fromInput).toBeEnabled();
    expect(toInput).toBeEnabled();
    expect(allPeriodSwitch).not.toBeChecked();
    expect(cleanupButton).toBeDisabled();
    expect(resetButton).toBeEnabled();

    // Equal timestamps (from === to)
    await pickDateTime('from', 10, '12', '30');
    await pickDateTime('to', 10, '12', '30');

    expect(screen.getByText('Начало периода должно быть раньше конца')).toBeVisible();
    expect(cleanupButton).toBeDisabled();
    expect(resetButton).toBeEnabled();

    // Toggle "Весь период" ON -> disables pickers, hides error, enables cleanup
    fireEvent.click(allPeriodSwitch);

    expect(fromInput).toBeDisabled();
    expect(toInput).toBeDisabled();
    expect(screen.queryByText('Начало периода должно быть раньше конца')).not.toBeInTheDocument();
    expect(cleanupButton).toBeEnabled();

    // Toggle "Весь период" back OFF -> re-enables pickers and restores validation error
    fireEvent.click(allPeriodSwitch);

    expect(fromInput).toBeEnabled();
    expect(toInput).toBeEnabled();
    expect(screen.getByText('Начало периода должно быть раньше конца')).toBeVisible();
    expect(cleanupButton).toBeDisabled();
  });

  it('отправляет POST /admin-api/v1/data/cleanup с точными UTC-метками и закрывает модалку', async () => {
    const requests: CleanupDataInputBody[] = [];
    server.use(
      http.post('*/admin-api/v1/data/cleanup', async ({ request }) => {
        requests.push((await request.json()) as CleanupDataInputBody);
        return HttpResponse.json<DataCleanupOutputBody>({
          deleted_groups: 2,
          deleted_events: 14,
        });
      })
    );

    renderScreen();

    await pickDateTime('from', 10, '09', '15');
    await pickDateTime('to', 15, '18', '45');

    const cleanupButton = screen.getByRole('button', { name: 'Очистить БД' });
    expect(cleanupButton).toBeEnabled();
    fireEvent.click(cleanupButton);

    const dialog = await screen.findByRole('dialog');
    expect(
      within(dialog).getByText(
        `с ${currentMonthDisplay(10, '09', '15')} UTC по ${currentMonthDisplay(15, '18', '45')} UTC`
      )
    ).toBeVisible();
    expect(
      within(dialog).getByText('Действие необратимо. Группы с решением и их события сохранятся.')
    ).toBeVisible();

    // Cancel closes modal without sending HTTP request
    fireEvent.click(within(dialog).getByRole('button', { name: 'Отмена' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    expect(requests).toHaveLength(0);

    // Confirm sends exact UTC payload and shows green notification
    fireEvent.click(cleanupButton);
    const confirmDialog = await screen.findByRole('dialog');
    fireEvent.click(within(confirmDialog).getByRole('button', { name: 'Очистить' }));

    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await waitFor(() => expectNotificationTone('Удалено: 2 группы, 14 событий', 'green'));
    expect(requests).toEqual([
      {
        from: currentMonthIso(10, '09', '15'),
        to: currentMonthIso(15, '18', '45'),
      },
    ]);
  });

  it('поддерживает полуоткрытый период (только from или только to) и «Весь период» ({})', async () => {
    const requests: CleanupDataInputBody[] = [];
    server.use(
      http.post('*/admin-api/v1/data/cleanup', async ({ request }) => {
        requests.push((await request.json()) as CleanupDataInputBody);
        return HttpResponse.json<DataCleanupOutputBody>({
          deleted_groups: 1,
          deleted_events: 1,
        });
      })
    );

    renderScreen();

    // Only `from`
    await pickDateTime('from', 10, '08', '00');
    fireEvent.click(screen.getByRole('button', { name: 'Очистить БД' }));
    let dialog = await screen.findByRole('dialog');
    expect(within(dialog).getByText(`с ${currentMonthDisplay(10, '08', '00')} UTC`)).toBeVisible();
    fireEvent.click(within(dialog).getByRole('button', { name: 'Очистить' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await waitFor(() => expectNotificationTone('Удалено: 1 группа, 1 событие', 'green'));

    // Clear `from`, set only `to`
    fireEvent.click(screen.getByRole('button', { name: 'Очистить начало периода' }));
    await pickDateTime('to', 15, '20', '30');
    fireEvent.click(screen.getByRole('button', { name: 'Очистить БД' }));
    dialog = await screen.findByRole('dialog');
    expect(within(dialog).getByText(`по ${currentMonthDisplay(15, '20', '30')} UTC`)).toBeVisible();
    fireEvent.click(within(dialog).getByRole('button', { name: 'Очистить' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());

    // Toggle "Весь период" ON -> sends {}
    fireEvent.click(screen.getByLabelText('Весь период'));
    fireEvent.click(screen.getByRole('button', { name: 'Очистить БД' }));
    dialog = await screen.findByRole('dialog');
    expect(within(dialog).getByText('Весь период')).toBeVisible();
    fireEvent.click(within(dialog).getByRole('button', { name: 'Очистить' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());

    expect(requests).toEqual([
      { from: currentMonthIso(10, '08', '00') },
      { to: currentMonthIso(15, '20', '30') },
      {},
    ]);
  });

  it('выполняет полный сброс расследований независимо от невалидного периода', async () => {
    let resetCalls = 0;
    server.use(
      http.post('*/admin-api/v1/data/reset', () => {
        resetCalls++;
        return HttpResponse.json<DataCleanupOutputBody>({
          deleted_groups: 5,
          deleted_events: 42,
        });
      })
    );

    renderScreen();

    // Set invalid period (from > to)
    await pickDateTime('from', 15, '12', '00');
    await pickDateTime('to', 10, '12', '00');
    expect(screen.getByRole('button', { name: 'Очистить БД' })).toBeDisabled();

    const resetButton = screen.getByRole('button', { name: 'Сбросить данные расследований' });
    expect(resetButton).toBeEnabled();
    fireEvent.click(resetButton);

    const dialog = await screen.findByRole('dialog');
    expect(
      within(dialog).getByText(
        'Будут удалены все события, данные графа, группы и решения аналитиков. Действие необратимо'
      )
    ).toBeVisible();

    // Cancel closes without request
    fireEvent.click(within(dialog).getByRole('button', { name: 'Отмена' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    expect(resetCalls).toBe(0);

    // Confirm calls POST /admin-api/v1/data/reset
    fireEvent.click(resetButton);
    const confirmDialog = await screen.findByRole('dialog');
    fireEvent.click(within(confirmDialog).getByRole('button', { name: 'Сбросить' }));

    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await waitFor(() => expectNotificationTone('Удалено: 5 групп, 42 события', 'green'));
    expect(resetCalls).toBe(1);
  });

  it('защищает от двойной отправки при очистке и блокирует закрытие модалки во время запроса', async () => {
    let requests = 0;
    let resolveCleanup!: () => void;
    server.use(
      http.post('*/admin-api/v1/data/cleanup', async () => {
        requests++;
        await new Promise<void>((resolve) => {
          resolveCleanup = resolve;
        });
        return HttpResponse.json<DataCleanupOutputBody>({
          deleted_groups: 0,
          deleted_events: 0,
        });
      })
    );

    renderScreen();

    fireEvent.click(screen.getByLabelText('Весь период'));
    fireEvent.click(screen.getByRole('button', { name: 'Очистить БД' }));

    const dialog = await screen.findByRole('dialog');
    const confirmButton = within(dialog).getByRole('button', { name: 'Очистить' });
    const cancelButton = within(dialog).getByRole('button', { name: 'Отмена' });

    // Synchronous double-click before React re-renders
    fireEvent.click(confirmButton);
    fireEvent.click(confirmButton);

    await waitFor(() => expect(confirmButton).toHaveAttribute('data-loading', 'true'));
    expect(confirmButton).toBeDisabled();
    expect(cancelButton).toBeDisabled();
    expect(
      screen.getByRole('button', { name: 'Сбросить данные расследований', hidden: true })
    ).toBeDisabled();

    // Clicking again or pressing Escape while pending does nothing
    fireEvent.click(confirmButton);
    fireEvent.keyDown(dialog, { key: 'Escape' });
    expect(screen.getByRole('dialog')).toBeVisible();
    expect(requests).toBe(1);

    resolveCleanup();

    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await waitFor(() => expectNotificationTone('Удалено: 0 групп, 0 событий', 'green'));
  });

  it('защищает от двойной отправки при полном сбросе и блокирует закрытие модалки во время запроса', async () => {
    let requests = 0;
    let resolveReset!: () => void;
    server.use(
      http.post('*/admin-api/v1/data/reset', async () => {
        requests++;
        await new Promise<void>((resolve) => {
          resolveReset = resolve;
        });
        return HttpResponse.json<DataCleanupOutputBody>({
          deleted_groups: 3,
          deleted_events: 21,
        });
      })
    );

    renderScreen();

    // Enable cleanup button beforehand so we can assert it becomes disabled while reset is pending
    fireEvent.click(screen.getByLabelText('Весь период'));
    expect(screen.getByRole('button', { name: 'Очистить БД' })).toBeEnabled();

    fireEvent.click(screen.getByRole('button', { name: 'Сбросить данные расследований' }));
    const dialog = await screen.findByRole('dialog');
    const confirmButton = within(dialog).getByRole('button', { name: 'Сбросить' });

    fireEvent.click(confirmButton);
    fireEvent.click(confirmButton);

    await waitFor(() => expect(confirmButton).toHaveAttribute('data-loading', 'true'));
    expect(confirmButton).toBeDisabled();
    expect(within(dialog).getByRole('button', { name: 'Отмена' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Очистить БД', hidden: true })).toBeDisabled();

    // Clicking again or pressing Escape while pending does nothing
    fireEvent.click(confirmButton);
    fireEvent.keyDown(dialog, { key: 'Escape' });
    expect(screen.getByRole('dialog')).toBeVisible();
    expect(requests).toBe(1);

    resolveReset();

    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await waitFor(() => expectNotificationTone('Удалено: 3 группы, 21 событие', 'green'));
  });

  it('закрывает модалку и показывает красное уведомление с detail и запасной текст при ошибках очистки', async () => {
    server.use(
      http.post('*/admin-api/v1/data/cleanup', () =>
        problem(500, 'Internal Server Error', 'Database cleanup timed out')
      )
    );

    renderScreen();

    fireEvent.click(screen.getByLabelText('Весь период'));
    fireEvent.click(screen.getByRole('button', { name: 'Очистить БД' }));
    let dialog = await screen.findByRole('dialog');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Очистить' }));

    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await waitFor(() => expectNotificationTone('Database cleanup timed out', 'red'));

    // Empty detail fallback
    server.use(
      http.post('*/admin-api/v1/data/cleanup', () => new HttpResponse(null, { status: 502 }))
    );

    fireEvent.click(screen.getByRole('button', { name: 'Очистить БД' }));
    dialog = await screen.findByRole('dialog');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Очистить' }));

    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await waitFor(() => expectNotificationTone('Не удалось очистить данные', 'red'));

    // Network error fallback
    notifications.clean();
    server.use(http.post('*/admin-api/v1/data/cleanup', () => HttpResponse.error()));

    fireEvent.click(screen.getByRole('button', { name: 'Очистить БД' }));
    dialog = await screen.findByRole('dialog');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Очистить' }));

    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await waitFor(() => expectNotificationTone('Не удалось очистить данные', 'red'));
  });

  it('работает с дефолтными MSW-моками очистки и сброса, а мок очистки валидирует from < to', async () => {
    renderScreen();

    // Default MSW cleanup handler returns 200 { deleted_groups: 2, deleted_events: 14 }
    fireEvent.click(screen.getByLabelText('Весь период'));
    fireEvent.click(screen.getByRole('button', { name: 'Очистить БД' }));
    let dialog = await screen.findByRole('dialog');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Очистить' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await waitFor(() => expectNotificationTone('Удалено: 2 группы, 14 событий', 'green'));

    // Default MSW reset handler returns 200 { deleted_groups: 5, deleted_events: 42 }
    fireEvent.click(screen.getByRole('button', { name: 'Сбросить данные расследований' }));
    dialog = await screen.findByRole('dialog');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Сбросить' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await waitFor(() => expectNotificationTone('Удалено: 5 групп, 42 события', 'green'));

    // Default MSW cleanup handler rejects invalid period (from >= to) with 422 ErrorModel
    const invalidResponse = await fetch('http://localhost/admin-api/v1/data/cleanup', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        from: '2026-04-15T12:00:00.000Z',
        to: '2026-04-10T12:00:00.000Z',
      }),
    });
    expect(invalidResponse.status).toBe(422);
    expect(await invalidResponse.json()).toMatchObject({
      status: 422,
      detail: 'cleanup period start must be before end',
    });

    // Rejects array body (400) and non-string from/to fields (422)
    const arrayBodyResponse = await fetch('http://localhost/admin-api/v1/data/cleanup', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify([]),
    });
    expect(arrayBodyResponse.status).toBe(400);

    const nonStringFieldResponse = await fetch('http://localhost/admin-api/v1/data/cleanup', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ from: 12345 }),
    });
    expect(nonStringFieldResponse.status).toBe(422);
  });

  it('закрывает модалку и показывает красное уведомление с detail и запасной текст при ошибках сброса', async () => {
    server.use(
      http.post('*/admin-api/v1/data/reset', () =>
        problem(502, 'Bad Gateway', 'graph-api is unavailable')
      )
    );

    renderScreen();

    fireEvent.click(screen.getByRole('button', { name: 'Сбросить данные расследований' }));
    let dialog = await screen.findByRole('dialog');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Сбросить' }));

    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await waitFor(() => expectNotificationTone('graph-api is unavailable', 'red'));

    // Network error fallback
    server.use(http.post('*/admin-api/v1/data/reset', () => HttpResponse.error()));

    fireEvent.click(screen.getByRole('button', { name: 'Сбросить данные расследований' }));
    dialog = await screen.findByRole('dialog');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Сбросить' }));

    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await waitFor(() => expectNotificationTone('Не удалось сбросить данные расследований', 'red'));
  });

  it('показывает текст 409 ошибки при очистке за период и при полном сбросе во время сценария', async () => {
    server.use(
      http.post('*/admin-api/v1/data/cleanup', () =>
        problem(409, 'Conflict', 'Дождитесь окончания текущего сценария или очистки')
      ),
      http.post('*/admin-api/v1/data/reset', () =>
        problem(409, 'Conflict', 'Дождитесь окончания текущего сценария или очистки')
      )
    );

    renderScreen();

    fireEvent.click(screen.getByLabelText('Весь период'));
    fireEvent.click(screen.getByRole('button', { name: 'Очистить БД' }));
    let dialog = await screen.findByRole('dialog');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Очистить' }));

    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await waitFor(() =>
      expectNotificationTone('Дождитесь окончания текущего сценария или очистки', 'red')
    );

    notifications.clean();

    fireEvent.click(screen.getByRole('button', { name: 'Сбросить данные расследований' }));
    dialog = await screen.findByRole('dialog');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Сбросить' }));

    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await waitFor(() =>
      expectNotificationTone('Дождитесь окончания текущего сценария или очистки', 'red')
    );
  });
});
