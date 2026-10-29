import { Box, Button, Group, Loader, Skeleton, Stack, Text, Title } from '@mantine/core';
import { notifications } from '@mantine/notifications';
import { useQueryClient } from '@tanstack/react-query';
import { CircleCheck, Info, Send, TriangleAlert, Unlink } from 'lucide-react';
import type { ReactNode } from 'react';
import { useEffect, useState } from 'react';
import QRCode from 'react-qr-code';
import { errorMessage } from '../../api/errors';
import {
  getGetTelegramStatusQueryKey,
  useGetTelegramStatus,
  useSendTelegramTest,
  useStartTelegramLink,
  useUnlinkTelegram,
} from '../../api/gen/endpoints/telegram/telegram';
import { t } from '../../i18n/t';
import { CaptureTargetField } from './CaptureTargetField';
import { ReminderButtonsField } from './ReminderButtonsField';

/** The status line of brief §10.5: an icon 16 next to a 13/20 text, 8 px apart. */
const statusGap = 8;

/** The QR square of P-16.1: 160 px of code, 8 px of padding, both themes. */
const qrSize = 160;

/**
 * TelegramSection is the Telegram block of P-18, right after the general
 * section: the H2 title, one status line for the state of the Bot (P-16.1) and
 * the actions that belong to it. While the state is `pending` the page polls
 * the status every two seconds, and the deep link of the last link request
 * stays on screen. While a chat is Linked (brief 12.1 #20), the phase T settings
 * follow 16 px under the actions.
 */
export function TelegramSection() {
  const queryClient = useQueryClient();
  const [deepLink, setDeepLink] = useState<string | null>(null);

  const status = useGetTelegramStatus({
    query: {
      refetchInterval: (query) => (query.state.data?.state === 'pending' ? 2000 : false),
    },
  });

  const data = status.data;

  // A state other than pending means the code is gone: used, replaced or
  // expired. The kept deep link would only confuse.
  useEffect(() => {
    if (data !== undefined && data.state !== 'pending') {
      setDeepLink(null);
    }
  }, [data]);

  const invalidate = () =>
    queryClient.invalidateQueries({ queryKey: getGetTelegramStatusQueryKey() });

  const startLink = useStartTelegramLink({
    mutation: {
      onSuccess: (link) => {
        setDeepLink(link.deepLink);
        void invalidate();
      },
      onError: (error: unknown) =>
        notifications.show({ color: 'red', message: errorMessage(error) }),
    },
  });

  const sendTest = useSendTelegramTest({
    mutation: {
      onSuccess: (result) =>
        notifications.show(
          result.urlButtonAccepted
            ? {
                color: 'green',
                icon: <CircleCheck size={16} />,
                message: t('settings.telegram.testSent'),
              }
            : {
                color: 'yellow',
                icon: <TriangleAlert size={16} />,
                message: t('settings.telegram.urlButtonRejected'),
              },
        ),
      onError: () =>
        notifications.show({
          color: 'red',
          icon: <TriangleAlert size={16} />,
          message: t('settings.telegram.testFailed'),
        }),
    },
  });

  const unlink = useUnlinkTelegram({
    mutation: {
      onSuccess: () => {
        setDeepLink(null);
        void invalidate();
      },
      onError: (error: unknown) =>
        notifications.show({ color: 'red', message: errorMessage(error) }),
    },
  });

  const connecting = (
    <Button
      variant="filled"
      size="sm"
      w="fit-content"
      leftSection={<Send size={16} />}
      loading={startLink.isPending}
      onClick={() => startLink.mutate()}
    >
      {t('settings.telegram.connect')}
    </Button>
  );

  const disconnect = (
    <Button
      variant="default"
      size="sm"
      leftSection={<Unlink size={16} />}
      loading={unlink.isPending}
      onClick={() => unlink.mutate()}
    >
      {t('settings.telegram.unlink')}
    </Button>
  );

  const testButton = (
    <Button
      variant="default"
      size="sm"
      leftSection={<Send size={16} />}
      loading={sendTest.isPending}
      onClick={() => sendTest.mutate()}
    >
      {t('settings.telegram.sendTest')}
    </Button>
  );

  let body: ReactNode = <Skeleton height={20} width={240} />;

  if (status.isError) {
    body = (
      <Text fz={13} lh="20px" c="dimmed">
        {errorMessage(status.error)}
      </Text>
    );
  } else if (data !== undefined) {
    switch (data.state) {
      case 'not_configured':
        body = (
          <>
            <StatusLine
              icon={<Info size={16} color="var(--mantine-color-dimmed)" />}
              text={t('settings.telegram.notConfigured')}
            />
            <Text fz={12} lh="18px" c="dimmed">
              {t('settings.telegram.notConfiguredHint')}
            </Text>
          </>
        );
        break;
      case 'token_invalid':
        body = (
          <StatusLine
            icon={<TriangleAlert size={16} color="var(--mj-overdue)" />}
            text={t('settings.telegram.tokenInvalid')}
          />
        );
        break;
      case 'blocked':
        body = (
          <>
            <StatusLine
              icon={<TriangleAlert size={16} color="var(--mj-overdue)" />}
              text={t('settings.telegram.blocked')}
            />
            <Group gap={statusGap}>{disconnect}</Group>
          </>
        );
        break;
      case 'linked':
        body = (
          <>
            <StatusLine
              icon={<CircleCheck size={16} color="var(--mj-final)" />}
              text={t('settings.telegram.linked', { name: data.displayName ?? '' })}
            />
            <Group gap={statusGap}>
              {testButton}
              {disconnect}
            </Group>
          </>
        );
        break;
      case 'pending':
        body =
          deepLink === null ? (
            <>
              <PendingLine />
              <Group gap={statusGap}>{connecting}</Group>
            </>
          ) : (
            <>
              <PendingLine />
              <Stack gap={12} w="fit-content">
                <Button
                  component="a"
                  href={deepLink}
                  target="_blank"
                  rel="noopener noreferrer"
                  variant="filled"
                  size="sm"
                  w="fit-content"
                  leftSection={<Send size={16} />}
                >
                  {t('settings.telegram.openInTelegram')}
                </Button>
                <Box
                  p={8}
                  bg="white"
                  w="fit-content"
                  style={{ border: '1px solid var(--mj-border)', borderRadius: 4 }}
                >
                  <QRCode value={deepLink} size={qrSize} fgColor="#000000" bgColor="#ffffff" />
                </Box>
              </Stack>
            </>
          );
        break;
      default:
        // `none`: a token exists, no chat is linked yet.
        body = (
          <>
            <Text fz={13} lh="20px" c="dimmed">
              {t('settings.telegram.none')}
            </Text>
            <Group gap={statusGap}>{connecting}</Group>
          </>
        );
    }
  }

  return (
    <Box>
      <Title order={2}>{t('settings.telegram.title')}</Title>
      <Stack gap={12} mt={12}>
        {body}
      </Stack>
      {data?.state === 'linked' ? (
        <Stack gap={16} mt={16}>
          <CaptureTargetField />
          <ReminderButtonsField />
        </Stack>
      ) : null}
    </Box>
  );
}

/** PendingLine is the status line of `pending`: `Loader` size xs, then the text. */
function PendingLine() {
  return (
    <Group gap={statusGap} wrap="nowrap">
      <Loader size="xs" />
      <Text fz={13} lh="20px">
        {t('settings.telegram.pending')}
      </Text>
    </Group>
  );
}

/** StatusLine is the icon 16 plus 13/20 text line of brief §10.5. */
function StatusLine({ icon, text }: { icon: ReactNode; text: string }) {
  return (
    <Group gap={statusGap} wrap="nowrap">
      {icon}
      <Text fz={13} lh="20px">
        {text}
      </Text>
    </Group>
  );
}
