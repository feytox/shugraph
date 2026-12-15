import { Anchor, Container, Group, MantineProvider, Title } from '@mantine/core';
import { Notifications } from '@mantine/notifications';
import { ScenariosRunner } from '@/features/scenarios-runner/ScenariosRunner';
import { theme } from '@/theme';
import classes from '@/App.module.css';

export function App() {
  return (
    <MantineProvider theme={theme}>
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
            <ScenariosRunner />
          </Container>
        </main>
      </div>
    </MantineProvider>
  );
}
