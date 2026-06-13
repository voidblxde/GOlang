import { Badge, Card, Group, Loader, SimpleGrid, Stack, Text, Title } from '@mantine/core';
import { IconTrendingDown, IconTrendingUp, IconWallet } from '@tabler/icons-react';
import { useEffect, useState } from 'react';
import { api } from '@/api/client';
import type { Account, Analytics } from '@/api/types';
import { formatRub } from '@/api/types';

export function DashboardPage() {
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [analytics, setAnalytics] = useState<Analytics | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    Promise.all([api.get<Account[]>('/accounts'), api.get<Analytics>('/analytics')])
      .then(([a, an]) => {
        setAccounts(a ?? []);
        setAnalytics(an);
      })
      .finally(() => setLoading(false));
  }, []);

  if (loading) return <Loader mt="xl" />;

  const totalBalance = accounts.reduce((s, a) => s + a.balance, 0);

  return (
    <Stack gap="lg">
      <Title order={2}>Обзор</Title>

      <SimpleGrid cols={{ base: 1, sm: 2, lg: 4 }}>
        <Card shadow="sm" padding="lg" radius="md">
          <Group justify="space-between">
            <Text size="sm" c="dimmed">
              Общий баланс
            </Text>
            <IconWallet size={20} color="var(--mantine-color-indigo-6)" />
          </Group>
          <Text fw={700} size="xl" mt="xs">
            {formatRub(totalBalance)}
          </Text>
        </Card>
        <Card shadow="sm" padding="lg" radius="md">
          <Group justify="space-between">
            <Text size="sm" c="dimmed">
              Счета
            </Text>
            <Badge>{accounts.length}</Badge>
          </Group>
          <Text fw={700} size="xl" mt="xs">
            {accounts.length}
          </Text>
        </Card>
        <Card shadow="sm" padding="lg" radius="md">
          <Group justify="space-between">
            <Text size="sm" c="dimmed">
              Доход / расход (мес.)
            </Text>
            <IconTrendingUp size={20} color="green" />
          </Group>
          <Text fw={600} mt="xs" c="green">
            +{formatRub(analytics?.monthly_income ?? 0)}
          </Text>
          <Text size="sm" c="red">
            −{formatRub(analytics?.monthly_expenses ?? 0)}
          </Text>
        </Card>
        <Card shadow="sm" padding="lg" radius="md">
          <Group justify="space-between">
            <Text size="sm" c="dimmed">
              Ставка ЦБ + маржа
            </Text>
            <IconTrendingDown size={20} />
          </Group>
          <Text fw={700} size="xl" mt="xs">
            {analytics?.effective_credit_rate?.toFixed(2) ?? '-'}%
          </Text>
          <Text size="xs" c="dimmed">
            ЦБ: {analytics?.central_bank_rate?.toFixed(2) ?? '-'}%
          </Text>
        </Card>
      </SimpleGrid>
    </Stack>
  );
}
