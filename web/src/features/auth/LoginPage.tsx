import { Button, Center, Paper, PasswordInput, Text } from '@mantine/core';
import { useForm } from '@mantine/form';
import { useQueryClient } from '@tanstack/react-query';
import { useNavigate, useSearchParams } from 'react-router';
import { errorMessage, retryAfterMinutes } from '../../api/errors';
import { ApiError } from '../../api/fetcher';
import { useLogin } from '../../api/gen/endpoints/auth/auth';
import { t } from '../../i18n/t';
import classes from './LoginPage.module.css';
import { safeNext } from './next';

/** The P-17 copy of a failed login; every other error uses the common map. */
function passwordError(error: unknown): string {
  if (error instanceof ApiError && error.code === 'invalid_password') {
    return t('errors.invalid_password');
  }

  if (error instanceof ApiError && error.code === 'too_many_attempts') {
    return t('errors.too_many_attempts', { n: retryAfterMinutes(error) });
  }

  return errorMessage(error);
}

/** Brief §10.1: the one public page, outside the AppShell (P-17). */
export function LoginPage() {
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const form = useForm({ initialValues: { password: '' } });
  const login = useLogin({
    mutation: {
      onSuccess: () => {
        queryClient.clear();
        navigate(safeNext(searchParams.get('next')), { replace: true });
      },
      // The typed password stays; Mantine clears the error on the next change.
      onError: (error: unknown) => form.setFieldError('password', passwordError(error)),
    },
  });

  const submit = form.onSubmit((values) => {
    // An empty field is no login attempt: no request and no message.
    if (values.password === '') {
      return;
    }

    login.mutate({ data: { password: values.password } });
  });

  return (
    <Center mih="100dvh" px={16}>
      <Paper className={`mj-glass ${classes.panel}`} w="100%" maw={360} radius={16} p={24}>
        <form onSubmit={submit}>
          <Text fz="lg" lh="lg" fw={600} ta="center">
            {t('app.wordmark')}
          </Text>
          <PasswordInput
            mt={16}
            label={t('login.password')}
            autoFocus
            autoComplete="current-password"
            {...form.getInputProps('password')}
          />
          <Button type="submit" fullWidth mt={12} loading={login.isPending}>
            {t('login.submit')}
          </Button>
        </form>
      </Paper>
    </Center>
  );
}
