import { Container } from '@mantine/core';
import { Notifications } from '@mantine/notifications';
import { ShuGraphHeader } from '@shugraph/app-header';
import { ScenariosRunner } from '@/features/scenarios-runner/ScenariosRunner';
import classes from '@/App.module.css';

const analystWorkplaceLink = { label: 'Рабочее место аналитика', href: '/' };

export function App() {
  return (
    <>
      <Notifications position="bottom-right" />
      <div className={classes.page}>
        <ShuGraphHeader appLink={analystWorkplaceLink} />
        <main className={classes.main}>
          <Container size="md">
            <ScenariosRunner />
          </Container>
        </main>
      </div>
    </>
  );
}
