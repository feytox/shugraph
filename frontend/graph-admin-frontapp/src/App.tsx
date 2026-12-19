import { Container, Stack } from '@mantine/core';
import { DatesProvider } from '@mantine/dates';
import { Notifications } from '@mantine/notifications';
import { ShuGraphHeader } from '@shugraph/app-header';
import 'dayjs/locale/ru';
import { DataCleanup } from '@/features/data-cleanup/DataCleanup';
import { ScenariosRunner } from '@/features/scenarios-runner/ScenariosRunner';
import classes from '@/App.module.css';

const analystWorkplaceLink = { label: 'Рабочее место аналитика', href: '/' };

export function App() {
  return (
    <DatesProvider settings={{ locale: 'ru' }}>
      <Notifications position="bottom-right" />
      <div className={classes.page}>
        <ShuGraphHeader appLink={analystWorkplaceLink} />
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
  );
}
