import { ShuGraphHeader, useCurrentUser } from '@shugraph/app-header';

const adminsGroup = 'admins';
const adminLink = { label: 'Админка', href: '/admin/' };

export function AppHeader() {
  const { data: user, isError } = useCurrentUser();
  const isAdmin = !isError && Boolean(user?.groups?.includes(adminsGroup));

  return <ShuGraphHeader appLink={isAdmin ? adminLink : undefined} />;
}
