import { Anchor, Container, Group, MantineProvider, Stack, Title } from '@mantine/core';
import { DatesProvider } from '@mantine/dates';
import { Notifications } from '@mantine/notifications';
import dayjs from 'dayjs';
import 'dayjs/locale/ru';
import customParseFormat from 'dayjs/plugin/customParseFormat';
import utc from 'dayjs/plugin/utc';
import { DataCleanup } from '@/features/data-cleanup/DataCleanup';
import { ScenariosRunner } from '@/features/scenarios-runner/ScenariosRunner';
import { theme } from '@/theme';
import classes from '@/App.module.css';

dayjs.extend(utc);
dayjs.extend(customParseFormat);

export function App() {
  return (
    <MantineProvider theme={theme} env={import.meta.env.MODE === 'test' ? 'test' : undefined}>
      <DatesProvider settings={{ locale: 'ru' }}>
        <Notifications position="bottom-right" />
        <div className={classes.page}>
          <header className={classes.header}>
            <Container size="md" py="sm">
              <Group justify="space-between" align="center" gap="md">
                <Title order={1} size="h3">
                  ShuGraph Admin
                </Title>
                <Anchor href="/" size="sm">
                  Рабочее место аналитика
                </Anchor>
              </Group>
            </Container>
          </header>
          <main className={classes.main}>
            <Container size="md">
              <Stack gap="md">
                <ScenariosRunner />
                <DataCleanup />
              </Stack>
            </Container>
          </main>
        </div>
      </DatesProvider>
    </MantineProvider>
  );
}
