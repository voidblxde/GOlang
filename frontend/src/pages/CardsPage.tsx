import {
  Alert,
  Button,
  Card,
  Group,
  Loader,
  Modal,
  NumberInput,
  Select,
  SimpleGrid,
  Stack,
  Text,
  TextInput,
  Title,
} from '@mantine/core';
import { useDisclosure } from '@mantine/hooks';
import { notifications } from '@mantine/notifications';
import { IconCreditCard, IconPlus } from '@tabler/icons-react';
import { useCallback, useEffect, useState } from 'react';
import { api, ApiError } from '@/api/client';
import type { Account, Card as BankCard, CardDetails } from '@/api/types';
import { formatDate } from '@/api/types';

export function CardsPage() {
  const [cards, setCards] = useState<BankCard[]>([]);
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [loading, setLoading] = useState(true);
  const [newCard, setNewCard] = useState<CardDetails | null>(null);
  const [selectedDetails, setSelectedDetails] = useState<CardDetails | null>(null);
  const [createOpen, { open: openCreate, close: closeCreate }] = useDisclosure(false);
  const [payOpen, { open: openPay, close: closePay }] = useDisclosure(false);
  const [accountId, setAccountId] = useState<string | null>(null);
  const [payCardId, setPayCardId] = useState<string | null>(null);
  const [payAmount, setPayAmount] = useState<number | string>(500);
  const [payCvv, setPayCvv] = useState('');

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [c, a] = await Promise.all([api.get<BankCard[]>('/cards'), api.get<Account[]>('/accounts')]);
      setCards(c ?? []);
      setAccounts(a ?? []);
      if (a?.length) setAccountId(a[0].id);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const issueCard = async () => {
    if (!accountId) return;
    try {
      const card = await api.post<CardDetails>('/cards', { account_id: accountId });
      setNewCard(card);
      notifications.show({
        title: 'Карта выпущена',
        message: 'Запишите CVV',
        color: 'green',
      });
      closeCreate();
      load();
    } catch (e) {
      notifications.show({ title: 'Ошибка', message: (e as ApiError).message, color: 'red' });
    }
  };

  const viewCard = async (id: string) => {
    try {
      const details = await api.get<CardDetails>(`/cards/${id}`);
      setSelectedDetails(details);
    } catch (e) {
      notifications.show({ title: 'Ошибка', message: (e as ApiError).message, color: 'red' });
    }
  };

  const pay = async () => {
    if (!payCardId) return;
    try {
      await api.post(`/cards/${payCardId}/pay`, {
        amount: Number(payAmount),
        cvv: payCvv,
        description: 'Оплата картой',
      });
      notifications.show({ title: 'Оплата прошла', message: 'Списано с карты', color: 'green' });
      closePay();
      setPayCvv('');
    } catch (e) {
      notifications.show({ title: 'Ошибка', message: (e as ApiError).message, color: 'red' });
    }
  };

  if (loading) return <Loader mt="xl" />;

  return (
    <Stack gap="lg">
      <Group justify="space-between">
        <Title order={2}>Карты</Title>
        <Button leftSection={<IconPlus size={16} />} onClick={openCreate} disabled={!accounts.length}>
          Выпустить карту
        </Button>
      </Group>

      {newCard && (
        <Alert color="green" title="Новая карта" variant="light">
          <Text fw={600}>{newCard.number}</Text>
          <Text size="sm">Срок: {newCard.expiry}</Text>
          <Text size="sm" fw={700}>
            CVV: {newCard.cvv}
          </Text>
        </Alert>
      )}

      <SimpleGrid cols={{ base: 1, sm: 2 }}>
        {cards.map((card) => (
          <Card
            key={card.id}
            padding="lg"
            radius="md"
            style={{ background: '#2d2f3d', color: '#fff' }}
          >
            <Group justify="space-between">
              <IconCreditCard size={28} />
            </Group>
            <Text mt="xl" size="lg" ff="monospace">
              •••• •••• •••• ••••
            </Text>
            <Text size="xs" c="gray.4" mt="md">
              {formatDate(card.created_at)}
            </Text>
            <Group mt="md" gap="xs">
              <Button size="xs" variant="white" color="dark" onClick={() => viewCard(card.id)}>
                Просмотр
              </Button>
              <Button
                size="xs"
                variant="outline"
                color="gray"
                onClick={() => {
                  setPayCardId(card.id);
                  openPay();
                }}
              >
                Оплатить
              </Button>
            </Group>
          </Card>
        ))}
      </SimpleGrid>

      {selectedDetails && (
        <Card withBorder padding="lg">
          <Title order={5} mb="sm">
            Карта
          </Title>
          <Text ff="monospace" size="lg">
            {selectedDetails.number}
          </Text>
          <Text size="sm" c="dimmed">
            Срок: {selectedDetails.expiry}
          </Text>
        </Card>
      )}

      <Modal opened={createOpen} onClose={closeCreate} title="Выпуск карты">
        <Select
          label="Привязать к счёту"
          data={accounts.map((a) => ({ value: a.id, label: `${a.id.slice(0, 8)}... (${a.balance} RUB)` }))}
          value={accountId}
          onChange={setAccountId}
        />
        <Button fullWidth mt="md" onClick={issueCard}>
          Выпустить
        </Button>
      </Modal>

      <Modal opened={payOpen} onClose={closePay} title="Оплата картой">
        <Stack gap="sm">
          <NumberInput label="Сумма (RUB)" value={payAmount} onChange={setPayAmount} min={0.01} />
          <TextInput label="CVV" value={payCvv} onChange={(e) => setPayCvv(e.currentTarget.value)} maxLength={3} />
          <Button onClick={pay}>Оплатить</Button>
        </Stack>
      </Modal>
    </Stack>
  );
}
