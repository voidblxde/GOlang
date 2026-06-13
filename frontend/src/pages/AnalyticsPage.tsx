import { Card, Grid, Loader, RingProgress, SimpleGrid, Stack, Text, Title } from '@mantine/core';
import { BarChart } from '@mantine/charts';
import { useEffect, useState } from 'react';
import { api } from '@/api/client';
import type { Analytics } from '@/api/types';
import { formatRub } from '@/api/types';

export function AnalyticsPage() {
  const [data, setData] = useState<Analytics | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api
      .get<Analytics>('/analytics')
      .then(setData)
      .finally(() => setLoading(false));
  }, []);

  if (loading) return <Loader mt="xl" />;
  if (!data) return null;

  const chartData = [
    { category: 'Доходы', amount: data.monthly_income, color: 'teal.6' },
    { category: 'Расходы', amount: data.monthly_expenses, color: 'red.6' },
    { category: 'Кред. нагрузка', amount: data.credit_load, color: 'orange.6' },
  ];

  const creditUtil =
    data.total_credit_remaining > 0
      ? Math.min(100, (data.credit_load / (data.monthly_income || 1)) * 100)
      : 0;

  return (
    <Stack gap="lg">
      <Title order={2}>Аналитика</Title>

      <SimpleGrid cols={{ base: 1, sm: 2, lg: 4 }}>
        <Card shadow="sm" padding="lg">
          <Text size="sm" c="dimmed">
            Доходы за месяц
          </Text>
          <Text fw={700} size="xl" c="teal">
            {formatRub(data.monthly_income)}
          </Text>
        </Card>
        <Card shadow="sm" padding="lg">
          <Text size="sm" c="dimmed">
            Расходы за месяц
          </Text>
          <Text fw={700} size="xl" c="red">
            {formatRub(data.monthly_expenses)}
          </Text>
        </Card>
        <Card shadow="sm" padding="lg">
          <Text size="sm" c="dimmed">
            Кредитная нагрузка / мес.
          </Text>
          <Text fw={700} size="xl">
            {formatRub(data.credit_load)}
          </Text>
          <Text size="xs" c="dimmed">
            Активных кредитов: {data.active_credits}
          </Text>
        </Card>
        <Card shadow="sm" padding="lg">
          <Text size="sm" c="dimmed">
            Остаток по кредитам
          </Text>
          <Text fw={700} size="xl">
            {formatRub(data.total_credit_remaining)}
          </Text>
        </Card>
      </SimpleGrid>

      <Grid>
        <Grid.Col span={{ base: 12, md: 8 }}>
          <Card shadow="sm" padding="lg">
            <Title order={4} mb="md">
              Доходы vs расходы
            </Title>
            <BarChart
              h={280}
              data={chartData}
              dataKey="category"
              series={[{ name: 'amount', color: 'indigo.6' }]}
              tickLine="y"
            />
          </Card>
        </Grid.Col>
        <Grid.Col span={{ base: 12, md: 4 }}>
          <Card shadow="sm" padding="lg">
            <Title order={4} mb="md">
              Ставки ЦБ РФ
            </Title>
            <Stack align="center" gap="md">
              <RingProgress
                size={160}
                thickness={16}
                sections={[{ value: creditUtil, color: 'orange' }]}
                label={
                  <Text ta="center" size="xs">
                    Нагрузка
                    <br />
                    {creditUtil.toFixed(0)}%
                  </Text>
                }
              />
              <Text size="sm">
                Ключевая ставка ЦБ: <strong>{data.central_bank_rate.toFixed(2)}%</strong>
              </Text>
              <Text size="sm">
                Эффективная: <strong>{data.effective_credit_rate.toFixed(2)}%</strong>
              </Text>
            </Stack>
          </Card>
        </Grid.Col>
      </Grid>
    </Stack>
  );
}
