import { Box, Stack } from '@mantine/core';
import { CycleSection } from '../../../src/features/settings/CycleSection';

/**
 * CycleSheet is the design-only sheet 85 (brief §13, phase D): the Settings
 * section «Цикл» switched on, in a 640 px column at 24 px padding, on the body
 * background, without the app shell and without captions. The frame answers
 * `getCycle` with the frame 85 data of brief 10.5 (`./designData.ts`).
 */
export default function CycleSheet() {
  return (
    <Box p={24}>
      <Stack w={640}>
        <CycleSection />
      </Stack>
    </Box>
  );
}
