import { Box, Stack } from '@mantine/core';
import { TelegramSection } from '../../../src/features/settings/TelegramSection';

/**
 * BotButtonsSheet is the design-only sheet 84 (brief §13, task 048): the
 * Telegram section of the Settings page in the `linked` state with the
 * Telegram settings, in a 640 px column at 24 px padding, on the body
 * background, without the app shell and without captions. The section is the
 * product one (task 073); the frame answers the settings with the frame 84 data
 * of brief 10.5.
 */
export default function BotButtonsSheet() {
  return (
    <Box p={24}>
      <Stack w={640}>
        <TelegramSection />
      </Stack>
    </Box>
  );
}
