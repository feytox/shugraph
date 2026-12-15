import { Anchor, Avatar, Group, Menu, Text, Title, UnstyledButton } from '@mantine/core';
import { IconChevronDown } from '@tabler/icons-react';
import type { CurrentUser } from '@/api/client';
import { logoutUrl } from '@/features/app-header/logoutUrl';
import { ShuGraphMark } from '@/features/app-header/ShuGraphMark';
import { useCurrentUser } from '@/features/app-header/useCurrentUser';
import classes from '@/features/app-header/AppHeader.module.css';

const adminsGroup = 'admins';

export function AppHeader() {
  const { data: user, isError } = useCurrentUser();

  return (
    <header className={classes.header}>
      <Group gap="xs" wrap="nowrap">
        <ShuGraphMark className={classes.mark} />
        <Title order={1} size="md">
          ShuGraph
        </Title>
      </Group>
      {user && <UserMenu user={user} />}
      {isError && (
        <Anchor href={logoutUrl(window.location)} size="sm">
          Выйти
        </Anchor>
      )}
    </header>
  );
}

function UserMenu({ user }: { user: CurrentUser }) {
  return (
    <Menu position="bottom-end" width={220}>
      <Menu.Target>
        <UnstyledButton className={classes.user}>
          <Avatar size={24} color="blue" aria-hidden>
            {user.name.charAt(0).toUpperCase()}
          </Avatar>
          <Text size="sm" fw={500} truncate>
            {user.name}
          </Text>
          <IconChevronDown size={14} className={classes.chevron} aria-hidden />
        </UnstyledButton>
      </Menu.Target>
      <Menu.Dropdown>
        {user.groups?.includes(adminsGroup) && (
          <>
            <Menu.Item component="a" href="/admin/">
              Админка
            </Menu.Item>
            <Menu.Divider />
          </>
        )}
        <Menu.Item component="a" href={logoutUrl(window.location)}>
          Выйти
        </Menu.Item>
      </Menu.Dropdown>
    </Menu>
  );
}
