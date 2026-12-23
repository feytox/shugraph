import { MantineProvider } from '@mantine/core';
import { Notifications } from '@mantine/notifications';
import { act, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { createReplacingNotifier } from '@/shared/createReplacingNotifier';

const autoCloseMs = 4000;
const exitTransitionMs = 1000;

beforeEach(() => {
  vi.useFakeTimers();
  render(
    <MantineProvider env="test">
      <Notifications autoClose={autoCloseMs} />
    </MantineProvider>
  );
});

afterEach(() => {
  vi.useRealTimers();
});

function advanceTime(ms: number) {
  const renderStepMs = 100;
  for (let elapsedMs = 0; elapsedMs < ms; elapsedMs += renderStepMs) {
    act(() => vi.advanceTimersByTime(renderStepMs));
  }
}

it('заменяет своё прошлое уведомление и не трогает чужое', () => {
  const showRun = createReplacingNotifier();
  const showCleanup = createReplacingNotifier();

  act(() => showCleanup({ message: 'Очистка' }));
  act(() => showRun({ message: 'Первый запуск' }));
  act(() => showRun({ message: 'Второй запуск' }));
  advanceTime(exitTransitionMs);

  expect(screen.queryByText('Первый запуск')).not.toBeInTheDocument();
  expect(screen.getByText('Второй запуск')).toBeInTheDocument();
  expect(screen.getByText('Очистка')).toBeInTheDocument();
});

it('держит новое уведомление полное время, даже если старое почти истекло', () => {
  const show = createReplacingNotifier();

  act(() => show({ message: 'Старое' }));
  advanceTime(autoCloseMs - 100);
  act(() => show({ message: 'Новое' }));

  advanceTime(autoCloseMs - 100);
  expect(screen.getByText('Новое')).toBeInTheDocument();

  advanceTime(100 + exitTransitionMs);
  expect(screen.queryByText('Новое')).not.toBeInTheDocument();
});
