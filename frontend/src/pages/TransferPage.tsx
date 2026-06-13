import { Button, Card, NumberInput, Select, Stack, Text, TextInput, Title } from '@mantine/core';
import { notifications } from '@mantine/notifications';
import { useEffect, useState } from 'react';
import { api, ApiError } from '@/api/client';
import type { Account } from '@/api/types';
import { formatRub } from '@/api/types';

export function TransferPage() {
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [fromId, setFromId] = useState<string | null>(null);
  const [toId, setToId] = useState<string | null>(null);
  const [amount, setAmount] = useState<number | string>(1000);
  const [description, setDescription] = useState('');

  useEffect(() => {
    api.get<Account[]>('/accounts').then((a) => {
      setAccounts(a ?? []);
      if (a?.length >= 1) setFromId(a[0].id);
      if (a?.length >= 2) setToId(a[1].id);
    });
  }, []);

  const accountOptions = accounts.map((a) => ({
    value: a.id,
    label: `${a.id.slice(0, 8)}... (${a.balance.toFixed(2)} RUB)`,
  }));

  const transfer = async () => {
    if (!fromId || !toId) {
      notifications.show({ title: 'Нужно 2 счёта', message: 'Создайте ещё один счёт', color: 'yellow' });
      return;
    }
    try {
      await api.post('/transfer', {
        from_account_id: fromId,
        to_account_id: toId,
        amount: Number(amount),
        description,
      });
      notifications.show({ title: 'Перевод выполнен', message: formatRub(Number(amount)), color: 'green' });
      const updated = await api.get<Account[]>('/accounts');
      setAccounts(updated ?? []);
    } catch (e) {
      notifications.show({ title: 'Ошибка', message: (e as ApiError).message, color: 'red' });
    }
  };

  return (
    <Stack gap="lg" maw={480}>
      <Title order={2}>Перевод</Title>
      <Card shadow="sm" padding="lg" radius="md">
        <Stack gap="md">
          <Select label="Со счёта" data={accountOptions} value={fromId} onChange={setFromId} searchable />
          <Select label="На счёт" data={accountOptions} value={toId} onChange={setToId} searchable />
          <NumberInput label="Сумма (RUB)" value={amount} onChange={setAmount} min={0.01} decimalScale={2} />
          <TextInput label="Описание" value={description} onChange={(e) => setDescription(e.currentTarget.value)} />
          <Button onClick={transfer} disabled={accounts.length < 2}>
            Перевести
          </Button>
          {accounts.length < 2 && (
            <Text size="sm" c="dimmed">
              Создайте минимум 2 счета для перевода.
            </Text>
          )}
        </Stack>
      </Card>
    </Stack>
  );
}
