import {
  Badge,
  Button,
  Card,
  Group,
  Loader,
  Modal,
  NumberInput,
  SimpleGrid,
  Stack,
  Table,
  Text,
  Title,
} from '@mantine/core';
import { useDisclosure } from '@mantine/hooks';
import { notifications } from '@mantine/notifications';
import { IconPlus, IconTrendingUp } from '@tabler/icons-react';
import { useCallback, useEffect, useState } from 'react';
import { LineChart } from '@mantine/charts';
import { api, ApiError } from '@/api/client';
import type { Account, BalancePrediction, Transaction } from '@/api/types';
import { formatDate, formatRub } from '@/api/types';

export function AccountsPage() {
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [loading, setLoading] = useState(true);
  const [selected, setSelected] = useState<Account | null>(null);
  const [transactions, setTransactions] = useState<Transaction[]>([]);
  const [prediction, setPrediction] = useState<BalancePrediction | null>(null);
  const [createOpen, { open: openCreate, close: closeCreate }] = useDisclosure(false);
  const [depositOpen, { open: openDeposit, close: closeDeposit }] = useDisclosure(false);
  const [withdrawOpen, { open: openWithdraw, close: closeWithdraw }] = useDisclosure(false);
  const [predictOpen, { open: openPredict, close: closePredict }] = useDisclosure(false);
  const [initialBalance, setInitialBalance] = useState<number | string>(0);
  const [amount, setAmount] = useState<number | string>(1000);
  const [predictDays, setPredictDays] = useState<number | string>(30);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const data = await api.get<Account[]>('/accounts');
      setAccounts(data ?? []);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const selectAccount = async (acc: Account) => {
    setSelected(acc);
    const txs = await api.get<Transaction[]>(`/accounts/${acc.id}/transactions`);
    setTransactions(txs ?? []);
  };

  const createAccount = async () => {
    try {
      await api.post('/accounts', { initial_balance: Number(initialBalance) || 0 });
      notifications.show({ title: 'Счёт создан', message: 'Добавлен в список', color: 'green' });
      closeCreate();
      load();
    } catch (e) {
      notifications.show({ title: 'Ошибка', message: (e as ApiError).message, color: 'red' });
    }
  };

  const deposit = async () => {
    if (!selected) return;
    try {
      const updated = await api.post<Account>(`/accounts/${selected.id}/deposit`, {
        amount: Number(amount),
      });
      setSelected(updated);
      notifications.show({ title: 'Пополнение', message: formatRub(Number(amount)), color: 'green' });
      closeDeposit();
      load();
      selectAccount(updated);
    } catch (e) {
      notifications.show({ title: 'Ошибка', message: (e as ApiError).message, color: 'red' });
    }
  };

  const withdraw = async () => {
    if (!selected) return;
    try {
      const updated = await api.post<Account>(`/accounts/${selected.id}/withdraw`, {
        amount: Number(amount),
      });
      setSelected(updated);
      notifications.show({ title: 'Списание', message: 'Средства списаны', color: 'teal' });
      closeWithdraw();
      load();
      selectAccount(updated);
    } catch (e) {
      notifications.show({ title: 'Ошибка', message: (e as ApiError).message, color: 'red' });
    }
  };

  const loadPrediction = async () => {
    if (!selected) return;
    try {
      const data = await api.get<BalancePrediction>(
        `/accounts/${selected.id}/predict?days=${Number(predictDays) || 30}`,
      );
      setPrediction(data);
      openPredict();
    } catch (e) {
      notifications.show({ title: 'Ошибка', message: (e as ApiError).message, color: 'red' });
    }
  };

  if (loading) return <Loader mt="xl" />;

  return (
    <Stack gap="lg">
      <Group justify="space-between">
        <Title order={2}>Счета</Title>
        <Button leftSection={<IconPlus size={16} />} onClick={openCreate}>
          Новый счёт
        </Button>
      </Group>

      <SimpleGrid cols={{ base: 1, md: 2 }}>
        {accounts.map((acc) => (
          <Card
            key={acc.id}
            shadow="sm"
            padding="lg"
            radius="md"
            withBorder
            style={{
              cursor: 'pointer',
              borderColor: selected?.id === acc.id ? 'var(--mantine-color-indigo-5)' : undefined,
            }}
            onClick={() => selectAccount(acc)}
          >
            <Group justify="space-between">
              <Text fw={600}>{acc.currency}</Text>
              <Badge>{acc.id.slice(0, 8)}...</Badge>
            </Group>
            <Text size="xl" fw={700} mt="sm" c="indigo">
              {formatRub(acc.balance)}
            </Text>
            <Text size="xs" c="dimmed">
              от {formatDate(acc.created_at)}
            </Text>
          </Card>
        ))}
      </SimpleGrid>

      {selected && (
        <Card shadow="sm" padding="lg" radius="md">
          <Group justify="space-between" mb="md">
            <Title order={4}>Счет {selected.id.slice(0, 8)}...</Title>
            <Group>
              <Button size="sm" onClick={openDeposit}>
                Пополнить
              </Button>
              <Button size="sm" variant="light" onClick={openWithdraw}>
                Списать
              </Button>
              <Button size="sm" variant="outline" leftSection={<IconTrendingUp size={16} />} onClick={loadPrediction}>
                Прогноз
              </Button>
            </Group>
          </Group>
          <Table striped highlightOnHover>
            <Table.Thead>
              <Table.Tr>
                <Table.Th>Дата</Table.Th>
                <Table.Th>Тип</Table.Th>
                <Table.Th>Сумма</Table.Th>
                <Table.Th>Описание</Table.Th>
              </Table.Tr>
            </Table.Thead>
            <Table.Tbody>
              {transactions.length === 0 ? (
                <Table.Tr>
                  <Table.Td colSpan={4}>
                    <Text c="dimmed" ta="center">
                      Нет операций
                    </Text>
                  </Table.Td>
                </Table.Tr>
              ) : (
                transactions.map((tx) => (
                  <Table.Tr key={tx.id}>
                    <Table.Td>{formatDate(tx.created_at)}</Table.Td>
                    <Table.Td>
                      <Badge size="sm" variant="light">
                        {tx.type}
                      </Badge>
                    </Table.Td>
                    <Table.Td>{formatRub(tx.amount)}</Table.Td>
                    <Table.Td>{tx.description ?? '-'}</Table.Td>
                  </Table.Tr>
                ))
              )}
            </Table.Tbody>
          </Table>
        </Card>
      )}

      <Modal opened={createOpen} onClose={closeCreate} title="Создать счёт">
        <NumberInput label="Начальный баланс (RUB)" value={initialBalance} onChange={setInitialBalance} min={0} />
        <Button fullWidth mt="md" onClick={createAccount}>
          Создать
        </Button>
      </Modal>

      <Modal opened={depositOpen} onClose={closeDeposit} title="Пополнение">
        <NumberInput label="Сумма" value={amount} onChange={setAmount} min={0.01} decimalScale={2} />
        <Button fullWidth mt="md" onClick={deposit}>
          Пополнить
        </Button>
      </Modal>

      <Modal opened={withdrawOpen} onClose={closeWithdraw} title="Списание">
        <NumberInput label="Сумма" value={amount} onChange={setAmount} min={0.01} decimalScale={2} />
        <Button fullWidth mt="md" onClick={withdraw}>
          Списать
        </Button>
      </Modal>

      <Modal opened={predictOpen} onClose={closePredict} title="Прогноз баланса" size="lg">
        <NumberInput label="Дней (max 365)" value={predictDays} onChange={setPredictDays} min={1} max={365} mb="md" />
        {prediction && (
          <LineChart
            h={280}
            data={prediction.predictions.map((p) => ({
              date: formatDate(p.date),
              balance: p.balance,
            }))}
            dataKey="date"
            series={[{ name: 'balance', label: 'Баланс', color: 'indigo.6' }]}
            curveType="monotone"
          />
        )}
      </Modal>
    </Stack>
  );
}
