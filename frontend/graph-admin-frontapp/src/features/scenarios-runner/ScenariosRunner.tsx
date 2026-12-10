import { Button, Group, Loader, NumberInput, Paper, Stack, Text, Title } from '@mantine/core';
import { useState } from 'react';
import { useRunScenario } from '@/features/scenarios-runner/useRunScenario';
import { useScenarios } from '@/features/scenarios-runner/useScenarios';
import { ErrorNotice } from '@/shared/ErrorNotice';
import classes from '@/features/scenarios-runner/ScenariosRunner.module.css';

const DEFAULT_DELAY_SECONDS = 1;
const MIN_DELAY_SECONDS = 0;
const MAX_DELAY_SECONDS = 5;

function isValidDelay(value: number | string): value is number {
  return (
    typeof value === 'number' &&
    Number.isInteger(value) &&
    value >= MIN_DELAY_SECONDS &&
    value <= MAX_DELAY_SECONDS
  );
}

export function ScenariosRunner() {
  const [delay, setDelay] = useState<number | string>(DEFAULT_DELAY_SECONDS);
  const scenarios = useScenarios();
  const delayValid = isValidDelay(delay);

  return (
    <Paper withBorder p="md" radius="sm">
      <Stack gap="sm">
        <div className={classes.header}>
          <Title order={2} size="h4">
            Сценарии
          </Title>

          <NumberInput
            size="xs"
            label="Задержка между событиями (сек)"
            description={delayValid ? 'От 0 до 5' : undefined}
            min={MIN_DELAY_SECONDS}
            max={MAX_DELAY_SECONDS}
            step={1}
            allowDecimal={false}
            allowNegative={false}
            value={delay}
            onChange={setDelay}
            error={delayValid ? undefined : 'Укажите задержку от 0 до 5 секунд'}
            inputWrapperOrder={['label', 'input', 'description', 'error']}
            classNames={{
              root: classes.delayRoot,
              label: classes.delayLabel,
              wrapper: classes.delayWrapper,
              input: classes.delayInput,
              description: classes.delayDescription,
              error: classes.delayError,
            }}
          />
        </div>

        {scenarios.isPending && (
          <Group role="status" gap="xs">
            <Loader size="sm" />
            <Text size="sm">Загрузка сценариев…</Text>
          </Group>
        )}

        {scenarios.isError && (
          <ErrorNotice
            title="Не удалось загрузить список сценариев"
            wrapText
            onRetry={() => scenarios.refetch()}
            retrying={scenarios.isFetching}
          />
        )}

        {scenarios.data &&
          (scenarios.data.length > 0 ? (
            <ul className={classes.list} aria-label="Список сценариев">
              {scenarios.data.map((scenarioId) => (
                <ScenarioRow
                  key={scenarioId}
                  scenarioId={scenarioId}
                  delaySeconds={delayValid ? delay : undefined}
                />
              ))}
            </ul>
          ) : (
            <Text size="sm" c="dimmed">
              Список сценариев пуст
            </Text>
          ))}
      </Stack>
    </Paper>
  );
}

function ScenarioRow({
  scenarioId,
  delaySeconds,
}: {
  scenarioId: string;
  delaySeconds: number | undefined;
}) {
  const { pending, run } = useRunScenario(scenarioId);

  return (
    <li className={classes.row}>
      <Text fw={500} size="sm" className={classes.name}>
        {scenarioId}
      </Text>
      <Button
        variant="default"
        size="xs"
        loading={pending}
        disabled={delaySeconds === undefined}
        onClick={() => {
          if (delaySeconds !== undefined) {
            run(delaySeconds);
          }
        }}
      >
        Запустить
      </Button>
    </li>
  );
}
