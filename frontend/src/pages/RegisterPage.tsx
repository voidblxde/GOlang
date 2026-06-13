import {
  Anchor,
  Box,
  Button,
  Container,
  Paper,
  PasswordInput,
  Stack,
  Text,
  TextInput,
  Title,
} from '@mantine/core';
import { useForm } from '@mantine/form';
import { notifications } from '@mantine/notifications';
import { Link, useNavigate } from 'react-router-dom';
import { ApiError } from '@/api/client';
import { useAuth } from '@/context/AuthContext';

export function RegisterPage() {
  const { register } = useAuth();
  const navigate = useNavigate();
  const form = useForm({
    initialValues: { username: '', email: '', password: '', confirm: '' },
    validate: {
      username: (v: string) => (/^[a-zA-Z0-9_]{3,50}$/.test(v) ? null : '3-50 символов'),
      email: (v: string) => (/^\S+@\S+\.\S+$/.test(v) ? null : 'Некорректный email'),
      password: (v: string) =>
        /^(?=.*[a-z])(?=.*[A-Z])(?=.*\d).{8,}$/.test(v)
          ? null
          : 'минимум 8 символов, заглавная, строчная, цифра',
      confirm: (v: string, values: { password: string }) =>
        v === values.password ? null : 'Пароли не совпадают',
    },
  });

  const submit = form.onSubmit(async ({ username, email, password }) => {
    try {
      await register(username, email, password);
      notifications.show({ title: 'Регистрация', message: 'Аккаунт создан', color: 'green' });
      navigate('/');
    } catch (e) {
      notifications.show({
        title: 'Ошибка',
        message: e instanceof ApiError ? e.message : 'Не удалось зарегистрироваться',
        color: 'red',
      });
    }
  });

  return (
    <Box mih="100vh" bg="gray.1" style={{ display: 'flex', alignItems: 'center' }}>
      <Container size={420} w="100%">
        <Paper shadow="sm" p="xl" radius="md" withBorder>
          <Stack gap="md">
            <Title order={2} ta="center">
              Регистрация
            </Title>
            <form onSubmit={submit}>
              <Stack gap="sm">
                <TextInput label="Логин" placeholder="user1" {...form.getInputProps('username')} />
                <TextInput label="Email" {...form.getInputProps('email')} />
                <PasswordInput label="Пароль" {...form.getInputProps('password')} />
                <PasswordInput label="Подтверждение" {...form.getInputProps('confirm')} />
                <Button type="submit" fullWidth mt="sm">
                  Создать аккаунт
                </Button>
              </Stack>
            </form>
            <Text size="sm" ta="center">
              Уже есть аккаунт?{' '}
              <Anchor component={Link} to="/login" fw={600}>
                Войти
              </Anchor>
            </Text>
          </Stack>
        </Paper>
      </Container>
    </Box>
  );
}
