import {
  Badge,
  Button,
  Card,
  Group,
  Loader,
  Modal,
  NumberInput,
  Select,
  SimpleGrid,
  Stack,
  Table,
  Text,
  Title,
} from '@mantine/core';
import { useDisclosure } from '@mantine/hooks';
import { notifications } from '@mantine/notifications';
import { IconPlus } from '@tabler/icons-react';
import { useCallback, useEffect, useState } from 'react';
import { api, ApiError } from '@/api/client';
import type { Account, Credit, PaymentSchedule } from '@/api/types';
import { formatDate, formatRub } from '@/api/types';

export function CreditsPage() {
  const [credits, setCredits] = useState<Credit[]>([]);
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [schedule, setSchedule] = useState<PaymentSchedule[]>([]);
  const [selectedCredit, setSelectedCredit] = useState<Credit | null>(null);
  const [loading, setLoading] = useState(true);
  const [opened, { open, close }] = useDisclosure(false);
  const [accountId, setAccountId] = useState<string | null>(null);
  const [principal, setPrincipal] = useState<number | string>(100000);
  const [termMonths, setTermMonths] = useState<number | string>(12);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [c, a] = await Promise.all([api.get<Credit[]>('/credits'), api.get<Account[]>('/accounts')]);
      setCredits(c ?? []);
      setAccounts(a ?? []);
      if (a?.length) setAccountId(a[0].id);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const createCredit = async () => {
    if (!accountId) return;
    try {
      await api.post('/credits', {
        account_id: accountId,
        principal: Number(principal),
        term_months: Number(termMonths),
      });
      notifications.show({ title: 'Кредит оформлен', message: 'Средства зачислены', color: 'green' });
      close();
      load();
    } catch (e) {
      notifications.show({ title: 'Ошибка', message: (e as ApiError).message, color: 'red' });
    }
  };

  const loadSchedule = async (credit: Credit) => {
    setSelectedCredit(credit);
    try {
      const data = await api.get<PaymentSchedule[]>(`/credits/${credit.id}/schedule`);
      setSchedule(data ?? []);
    } catch (e) {
      notifications.show({ title: 'Ошибка', message: (e as ApiError).message, color: 'red' });
    }
  };

  if (loading) return <Loader mt="xl" />;

  return (
    <Stack gap="lg">
      <Group justify="space-between">
        <Title order={2}>Кредиты</Title>
        <Button leftSection={<IconPlus size={16} />} onClick={open} disabled={!accounts.length}>
          Оформить кредит
        </Button>
      </Group>

      <SimpleGrid cols={{ base: 1, md: 2 }}>
        {credits.map((c) => (
          <Card key={c.id} shadow="sm" padding="lg" radius="md" withBorder>
            <Group justify="space-between">
              <Badge color={c.status === 'active' ? 'green' : 'gray'}>{c.status}</Badge>
              <Text size="xs" c="dimmed">
                {c.term_months} мес.
              </Text>
            </Group>
            <Text fw={700} size="xl" mt="sm">
              {formatRub(c.principal)}
            </Text>
            <Text size="sm" c="dimmed">
              Ставка: {c.interest_rate.toFixed(2)}% · Платёж: {formatRub(c.monthly_payment)}
            </Text>
            <Text size="sm">Остаток: {formatRub(c.remaining)}</Text>
            <Button size="sm" variant="light" mt="md" onClick={() => loadSchedule(c)}>
              График платежей
            </Button>
          </Card>
        ))}
      </SimpleGrid>

      {selectedCredit && (
        <Card shadow="sm" padding="lg" radius="md">
          <Title order={4} mb="md">
            График {selectedCredit.id.slice(0, 8)}...
          </Title>
          <Table striped>
            <Table.Thead>
              <Table.Tr>
                <Table.Th>Дата</Table.Th>
                <Table.Th>Сумма</Table.Th>
                <Table.Th>Штраф</Table.Th>
                <Table.Th>Статус</Table.Th>
              </Table.Tr>
            </Table.Thead>
            <Table.Tbody>
              {schedule.map((p) => (
                <Table.Tr key={p.id}>
                  <Table.Td>{formatDate(p.due_date)}</Table.Td>
                  <Table.Td>{formatRub(p.amount)}</Table.Td>
                  <Table.Td>{p.penalty > 0 ? formatRub(p.penalty) : '-'}</Table.Td>
                  <Table.Td>
                    <Badge size="sm">{p.status}</Badge>
                  </Table.Td>
                </Table.Tr>
              ))}
            </Table.Tbody>
          </Table>
        </Card>
      )}

      <Modal opened={opened} onClose={close} title="Оформление кредита">
        <Stack gap="sm">
          <Select
            label="Счёт зачисления"
            data={accounts.map((a) => ({ value: a.id, label: a.id.slice(0, 8) + '...' }))}
            value={accountId}
            onChange={setAccountId}
          />
          <NumberInput label="Сумма (RUB)" value={principal} onChange={setPrincipal} min={1000} />
          <NumberInput label="Срок (мес.)" value={termMonths} onChange={setTermMonths} min={1} max={360} />
          <Button onClick={createCredit}>Оформить</Button>
        </Stack>
      </Modal>
    </Stack>
  );
}
