import { Container, MantineProvider } from '@mantine/core';
import { Notifications } from '@mantine/notifications';
import { AppHeader } from '@/features/app-header/AppHeader';
import { ScenariosRunner } from '@/features/scenarios-runner/ScenariosRunner';
import { theme } from '@/theme';
import classes from '@/App.module.css';

export function App() {
  return (
    <MantineProvider theme={theme} env={import.meta.env.MODE === 'test' ? 'test' : undefined}>
      <Notifications position="bottom-right" />
      <div className={classes.page}>
        <AppHeader />
        <main className={classes.main}>
          <Container size="md">
            <ScenariosRunner />
          </Container>
        </main>
      </div>
    </MantineProvider>
  );
}
