import { Anchor, Avatar, Group, Menu, Text, Title, UnstyledButton } from '@mantine/core';
import { IconChevronDown, IconLogout } from '@tabler/icons-react';
import { logoutUrl } from './logoutUrl';
import { ShuGraphMark } from './ShuGraphMark';
import { type CurrentUser, useCurrentUser } from './useCurrentUser';
import classes from './ShuGraphHeader.module.css';

export type AppLink = { label: string; href: string; group?: string };

type HeaderLinks = { appLink?: AppLink; logout?: string };

const menuOffsetPx = 10;

export function ShuGraphHeader({ appLink }: { appLink?: AppLink }) {
  const { data: user, isError } = useCurrentUser();
  const logout = logoutUrl(window.location);
  const visibleLink = appLink && canSee(appLink, isError ? undefined : user) ? appLink : undefined;

  return (
    <header className={classes.header}>
      <Group gap="xs" wrap="nowrap">
        <ShuGraphMark className={classes.mark} />
        <Title order={1} size="md">
          ShuGraph
        </Title>
      </Group>
      {isError ? (
        <FallbackLinks appLink={visibleLink} logout={logout} />
      ) : (
        user && <UserMenu user={user} appLink={visibleLink} logout={logout} />
      )}
    </header>
  );
}

function canSee(link: AppLink, user: CurrentUser | undefined) {
  return !link.group || Boolean(user?.groups?.includes(link.group));
}

function FallbackLinks({ appLink, logout }: HeaderLinks) {
  return (
    <Group gap="md" wrap="nowrap">
      {appLink && (
        <Anchor href={appLink.href} size="sm">
          {appLink.label}
        </Anchor>
      )}
      {logout && (
        <Anchor href={logout} size="sm">
          Выйти
        </Anchor>
      )}
    </Group>
  );
}

function UserMenu({ user, appLink, logout }: HeaderLinks & { user: CurrentUser }) {
  if (!appLink && !logout) {
    return (
      <div className={classes.user}>
        <UserName user={user} />
      </div>
    );
  }

  return (
    <Menu position="bottom-end" offset={menuOffsetPx} shadow="md" radius="sm">
      <Menu.Target>
        <UnstyledButton className={`${classes.user} ${classes.userButton}`}>
          <UserName user={user} />
          <IconChevronDown size={14} className={classes.chevron} aria-hidden />
        </UnstyledButton>
      </Menu.Target>
      <Menu.Dropdown>
        {appLink && (
          <Menu.Item component="a" href={appLink.href}>
            {appLink.label}
          </Menu.Item>
        )}
        {appLink && logout && <Menu.Divider />}
        {logout && (
          <Menu.Item component="a" href={logout} leftSection={<IconLogout size={14} aria-hidden />}>
            Выйти
          </Menu.Item>
        )}
      </Menu.Dropdown>
    </Menu>
  );
}

function UserName({ user }: { user: CurrentUser }) {
  return (
    <>
      <Avatar size={24} color="blue" aria-hidden>
        {user.name.charAt(0).toUpperCase()}
      </Avatar>
      <Text size="sm" fw={500} truncate>
        {user.name}
      </Text>
    </>
  );
}
