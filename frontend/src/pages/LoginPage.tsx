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

export function LoginPage() {
  const { login } = useAuth();
  const navigate = useNavigate();
  const form = useForm({
    initialValues: { email: '', password: '' },
    validate: {
      email: (v: string) => (/^\S+@\S+\.\S+$/.test(v) ? null : 'Некорректный email'),
      password: (v: string) => (v.length >= 8 ? null : 'Минимум 8 символов'),
    },
  });

  const submit = form.onSubmit(async (values) => {
    try {
      await login(values.email, values.password);
      notifications.show({ title: 'Вход выполнен', message: 'Успешно', color: 'green' });
      navigate('/');
    } catch (e) {
      notifications.show({
        title: 'Ошибка входа',
        message: e instanceof ApiError ? e.message : 'Не удалось войти',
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
              StepaBank
            </Title>
            <Text c="dimmed" size="sm" ta="center">
              Вход
            </Text>
            <form onSubmit={submit}>
              <Stack gap="sm">
                <TextInput label="Email" placeholder="user@example.com" {...form.getInputProps('email')} />
                <PasswordInput label="Пароль" placeholder="Password1" {...form.getInputProps('password')} />
                <Button type="submit" fullWidth mt="sm" size="md">
                  Войти
                </Button>
              </Stack>
            </form>
            <Text size="sm" ta="center">
              Нет аккаунта?{' '}
              <Anchor component={Link} to="/register" fw={600}>
                Регистрация
              </Anchor>
            </Text>
          </Stack>
        </Paper>
      </Container>
    </Box>
  );
}
