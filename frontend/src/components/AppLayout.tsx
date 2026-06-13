import {
  AppShell,
  Badge,
  Box,
  Burger,
  Group,
  NavLink,
  Text,
  ThemeIcon,
  Title,
  UnstyledButton,
} from '@mantine/core';
import { useDisclosure } from '@mantine/hooks';
import {
  IconArrowsExchange,
  IconChartBar,
  IconCreditCard,
  IconHome,
  IconLogout,
  IconReceipt,
  IconWallet,
} from '@tabler/icons-react';
import { NavLink as RouterNavLink, Outlet, useLocation } from 'react-router-dom';
import { useAuth } from '@/context/AuthContext';

const nav = [
  { to: '/', label: 'Обзор', icon: IconHome },
  { to: '/accounts', label: 'Счета', icon: IconWallet },
  { to: '/cards', label: 'Карты', icon: IconCreditCard },
  { to: '/transfer', label: 'Переводы', icon: IconArrowsExchange },
  { to: '/credits', label: 'Кредиты', icon: IconReceipt },
  { to: '/analytics', label: 'Аналитика', icon: IconChartBar },
];

export function AppLayout() {
  const [opened, { toggle }] = useDisclosure();
  const { user, logout } = useAuth();
  const location = useLocation();

  return (
    <AppShell
      header={{ height: 64 }}
      navbar={{ width: 260, breakpoint: 'sm', collapsed: { mobile: !opened } }}
      padding="md"
      styles={{
        main: { background: 'var(--mantine-color-gray-0)' },
        header: {
          background: '#fff',
          borderBottom: '1px solid var(--mantine-color-gray-3)',
        },
        navbar: { background: '#fff' },
      }}
    >
      <AppShell.Header>
        <Group h="100%" px="md" justify="space-between">
          <Group>
            <Burger opened={opened} onClick={toggle} hiddenFrom="sm" size="sm" />
            <Title order={3} fw={600}>
              StepaBank
            </Title>
            <Badge variant="light" color="gray" size="sm" visibleFrom="xs">
              RUB
            </Badge>
          </Group>
          <Group gap="sm">
            <Text size="sm" visibleFrom="xs">
              {user?.username}
            </Text>
            <UnstyledButton onClick={logout} aria-label="Выйти">
              <ThemeIcon variant="light" color="gray" size="lg" radius="xl">
                <IconLogout size={18} />
              </ThemeIcon>
            </UnstyledButton>
          </Group>
        </Group>
      </AppShell.Header>

      <AppShell.Navbar p="md">
        <Text size="xs" c="dimmed" tt="uppercase" fw={700} mb="sm">
          Разделы
        </Text>
        {nav.map(({ to, label, icon: Icon }) => (
          <NavLink
            key={to}
            component={RouterNavLink}
            to={to}
            end={to === '/'}
            label={label}
            leftSection={<Icon size={18} stroke={1.5} />}
            active={location.pathname === to}
            variant="light"
            mb={4}
          />
        ))}
      </AppShell.Navbar>

      <AppShell.Main>
        <Box maw={1200} mx="auto">
          <Outlet />
        </Box>
      </AppShell.Main>
    </AppShell>
  );
}
