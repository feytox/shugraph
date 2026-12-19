import { Button, Divider, Group, Modal, Paper, Stack, Switch, Text, Title } from '@mantine/core';
import { DateTimePicker } from '@mantine/dates';
import { IconAlertTriangle, IconCalendar, IconTrash } from '@tabler/icons-react';
import { useCallback, useState } from 'react';
import {
  formatCleanupPeriodLabel,
  formatPickerValueUtc,
  todayUtc,
  validateCleanupPeriod,
} from '@/features/data-cleanup/period';
import { useCleanupData, useResetData } from '@/features/data-cleanup/useDataCleanup';
import classes from '@/features/data-cleanup/DataCleanup.module.css';

export function DataCleanup() {
  const [from, setFrom] = useState<string | null>(null);
  const [to, setTo] = useState<string | null>(null);
  const [allPeriod, setAllPeriod] = useState(false);
  const [cleanupModalOpen, setCleanupModalOpen] = useState(false);
  const [resetModalOpen, setResetModalOpen] = useState(false);

  const closeCleanupModal = useCallback(() => setCleanupModalOpen(false), []);
  const closeResetModal = useCallback(() => setResetModalOpen(false), []);

  const cleanup = useCleanupData(closeCleanupModal);
  const reset = useResetData(closeResetModal);

  const anyPending = cleanup.pending || reset.pending;
  const periodValidation = validateCleanupPeriod(allPeriod, from, to);
  const periodLabel = formatCleanupPeriodLabel(allPeriod, from, to);
  const pickerDefaultDate = todayUtc();

  return (
    <Paper withBorder p="md" radius="sm">
      <Stack gap="md">
        <Title order={2} size="h4">
          Очистка данных
        </Title>

        <Stack gap="sm">
          <Stack gap={2}>
            <Text size="sm" fw={500}>
              Очистка за период
            </Text>
            <Text size="xs" c="dimmed">
              Удаляет события и группы за период. Группы с решением и их события сохранятся
            </Text>
          </Stack>

          <div className={classes.periodGrid}>
            <DateTimePicker
              label="Начало периода (UTC)"
              placeholder="ДД.ММ.ГГГГ ЧЧ:ММ"
              value={from}
              onChange={setFrom}
              valueFormat={formatPickerValueUtc}
              defaultDate={pickerDefaultDate}
              disabled={allPeriod || anyPending}
              clearable
              error={Boolean(periodValidation.error)}
              leftSection={<IconCalendar size={16} />}
              clearButtonProps={{ 'aria-label': 'Очистить начало периода' }}
              submitButtonProps={{ 'aria-label': 'Применить начало периода' }}
              timePickerProps={{
                hoursInputLabel: 'Часы начала',
                minutesInputLabel: 'Минуты начала',
              }}
            />

            <DateTimePicker
              label="Конец периода (UTC)"
              placeholder="ДД.ММ.ГГГГ ЧЧ:ММ"
              value={to}
              onChange={setTo}
              valueFormat={formatPickerValueUtc}
              defaultDate={pickerDefaultDate}
              disabled={allPeriod || anyPending}
              clearable
              error={Boolean(periodValidation.error)}
              leftSection={<IconCalendar size={16} />}
              clearButtonProps={{ 'aria-label': 'Очистить конец периода' }}
              submitButtonProps={{ 'aria-label': 'Применить конец периода' }}
              timePickerProps={{
                hoursInputLabel: 'Часы конца',
                minutesInputLabel: 'Минуты конца',
              }}
            />
          </div>

          {periodValidation.error && (
            <Text size="xs" c="red" role="alert">
              {periodValidation.error}
            </Text>
          )}

          <Group justify="space-between" align="center" wrap="wrap" gap="sm">
            <Switch
              label="Весь период"
              checked={allPeriod}
              disabled={anyPending}
              onChange={(event) => setAllPeriod(event.currentTarget.checked)}
            />

            <Button
              color="red"
              variant="light"
              size="sm"
              leftSection={<IconTrash size={16} />}
              disabled={!periodValidation.valid || anyPending}
              onClick={() => setCleanupModalOpen(true)}
            >
              Очистить БД
            </Button>
          </Group>
        </Stack>

        <Divider />

        <Group justify="space-between" align="center" wrap="wrap" gap="sm">
          <Stack gap={2} className={classes.resetInfo}>
            <Text size="sm" fw={500}>
              Полный сброс расследований
            </Text>
            <Text size="xs" c="dimmed">
              Удаляет все события, данные графа, группы и решения аналитиков
            </Text>
          </Stack>

          <Button
            color="red"
            variant="outline"
            size="sm"
            leftSection={<IconAlertTriangle size={16} />}
            disabled={anyPending}
            onClick={() => setResetModalOpen(true)}
          >
            Сбросить данные расследований
          </Button>
        </Group>
      </Stack>

      <Modal
        opened={cleanupModalOpen}
        onClose={() => {
          if (!cleanup.pending) {
            setCleanupModalOpen(false);
          }
        }}
        title="Подтверждение очистки БД"
        centered
        closeOnClickOutside={!cleanup.pending}
        closeOnEscape={!cleanup.pending}
        withCloseButton={!cleanup.pending}
        closeButtonProps={{ 'aria-label': 'Закрыть' }}
      >
        <Stack gap="md">
          <Text size="sm">
            Выбранный период:{' '}
            <Text span fw={600}>
              {periodLabel}
            </Text>
          </Text>
          <Text size="sm">Действие необратимо. Группы с решением и их события сохранятся.</Text>
          <Group justify="flex-end" gap="sm">
            <Button
              variant="default"
              disabled={cleanup.pending}
              onClick={() => setCleanupModalOpen(false)}
            >
              Отмена
            </Button>
            <Button
              color="red"
              loading={cleanup.pending}
              disabled={cleanup.pending}
              onClick={() => {
                if (periodValidation.valid) {
                  cleanup.execute(periodValidation.payload);
                }
              }}
            >
              Очистить
            </Button>
          </Group>
        </Stack>
      </Modal>

      <Modal
        opened={resetModalOpen}
        onClose={() => {
          if (!reset.pending) {
            setResetModalOpen(false);
          }
        }}
        title="Сброс данных расследований"
        centered
        closeOnClickOutside={!reset.pending}
        closeOnEscape={!reset.pending}
        withCloseButton={!reset.pending}
        closeButtonProps={{ 'aria-label': 'Закрыть' }}
      >
        <Stack gap="md">
          <Text size="sm">
            Будут удалены все события, данные графа, группы и решения аналитиков. Действие
            необратимо
          </Text>
          <Group justify="flex-end" gap="sm">
            <Button
              variant="default"
              disabled={reset.pending}
              onClick={() => setResetModalOpen(false)}
            >
              Отмена
            </Button>
            <Button
              color="red"
              loading={reset.pending}
              disabled={reset.pending}
              onClick={() => reset.execute()}
            >
              Сбросить
            </Button>
          </Group>
        </Stack>
      </Modal>
    </Paper>
  );
}
