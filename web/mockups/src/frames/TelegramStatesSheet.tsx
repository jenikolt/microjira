import { Box, Stack } from '@mantine/core';
import { type QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useState } from 'react';
import { getGetTelegramStatusQueryKey } from '../../../src/api/gen/endpoints/telegram/telegram';
import type { TelegramState, TelegramStatus } from '../../../src/api/gen/model';
import { createQueryClient } from '../../../src/api/queryClient';
import { TelegramSection } from '../../../src/features/settings/TelegramSection';
import type { Instance } from './types.ts';

/** `getTelegramStatus` as each Instance recorded it. */
const recordedStatuses = import.meta.glob<TelegramStatus>(
  '../../fixtures/recorded/*/get_telegram.json',
  { eager: true, import: 'default' },
);

/** The five sections of brief §13 row 81, in its order, with the Instance that recorded each state. */
const sections: { state: TelegramState; instance: Instance }[] = [
  { state: 'not_configured', instance: 'seed' },
  { state: 'token_invalid', instance: 'telegram-token-invalid' },
  { state: 'none', instance: 'telegram-none' },
  { state: 'pending', instance: 'telegram-pending' },
  { state: 'blocked', instance: 'telegram-blocked' },
];

/**
 * statusClient is the QueryClient of one section: it holds the recorded status
 * and never asks the fixture API for it, which answers one status per frame.
 * A disabled query also keeps the two-second poll of `pending` (P-16.1) off.
 */
function statusClient(state: TelegramState, instance: Instance): QueryClient {
  const status = recordedStatuses[`../../fixtures/recorded/${instance}/get_telegram.json`];
  if (status?.state !== state) {
    throw new Error(`instance ${instance} recorded no Telegram state ${state}`);
  }

  const client = createQueryClient();
  const queryKey = getGetTelegramStatusQueryKey();
  client.setQueryDefaults(queryKey, { enabled: false });
  client.setQueryData(queryKey, status);
  return client;
}

/**
 * TelegramStatesSheet is the design-only sheet 81 (brief §13): the Telegram
 * section of the Settings page five times, stacked in a 640 px column at 24 px
 * padding, 32 px apart, on the body background, without the app shell and
 * without captions. The state of a section is only its `data-telegram-state`.
 */
export default function TelegramStatesSheet() {
  const [clients] = useState(() =>
    sections.map(({ state, instance }) => statusClient(state, instance)),
  );

  return (
    <Box p={24}>
      <Stack w={640} gap={32}>
        {sections.map(({ state }, index) => (
          <QueryClientProvider key={state} client={clients[index] ?? createQueryClient()}>
            <div data-telegram-state={state}>
              <TelegramSection />
            </div>
          </QueryClientProvider>
        ))}
      </Stack>
    </Box>
  );
}
