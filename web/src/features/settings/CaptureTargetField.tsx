import { Box, Input, Select } from '@mantine/core';
import { notifications } from '@mantine/notifications';
import { useEffect, useState } from 'react';
import { errorMessage } from '../../api/errors';
import { useGetBoard } from '../../api/gen/endpoints/board/board';
import { useListProjects } from '../../api/gen/endpoints/projects/projects';
import { useGetSettings } from '../../api/gen/endpoints/settings/settings';
import type { Settings } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { useIsMobile } from '../../lib/useIsMobile';
import { useSaveSettings } from './useSaveSettings';

/** brief 10.5: the two capture Selects side by side on desktop. */
const selectWidth = 196;

/**
 * CaptureTargetField is the quick capture target of P-26.1 in the Telegram
 * section (P-18), `settings.telegram.capture`: the stored target once the
 * settings have loaded.
 */
export function CaptureTargetField() {
  const { data } = useGetSettings();

  return data === undefined ? null : <CaptureTarget settings={data} />;
}

/**
 * CaptureTarget is a Project, then a Column of its Board. A new Project takes
 * its Pool column, else its first Column, and saves it at once.
 */
function CaptureTarget({ settings }: { settings: Settings }) {
  const mobile = useIsMobile();
  const { save } = useSaveSettings();
  const projects = useListProjects();
  const [projectId, setProjectId] = useState(settings.telegramCaptureProjectId ?? null);
  const [columnId, setColumnId] = useState(settings.telegramCaptureColumnId ?? null);
  const board = useGetBoard(projectId ?? 0, { query: { enabled: projectId !== null } });
  const columns = board.data?.columns ?? [];

  // A Board without the chosen Column is the Board of a new Project pick; the
  // stored Column is on its Board on the first render, so nothing is saved then.
  useEffect(() => {
    if (columns.length === 0 || columns.some((column) => column.id === columnId)) {
      return;
    }

    const pool = columns.find((column) => column.isPool === true);
    choose((pool ?? columns[0]).id);
  });

  function choose(id: number) {
    setColumnId(id);
    save({ telegramCaptureColumnId: id }).catch((failure: unknown) => {
      notifications.show({ color: 'red', message: errorMessage(failure) });
    });
  }

  const width = mobile ? '100%' : selectWidth;

  return (
    <Input.Wrapper label={t('settings.telegram.capture')}>
      <Box mt={4} style={{ display: 'flex', flexDirection: mobile ? 'column' : 'row', gap: 8 }}>
        <Select
          aria-label={t('task.project')}
          w={width}
          data={(projects.data ?? []).map((project) => ({
            value: String(project.id),
            label: project.name,
          }))}
          value={projectId === null ? null : String(projectId)}
          allowDeselect={false}
          onChange={(value) => {
            if (value !== null && Number(value) !== projectId) {
              setProjectId(Number(value));
            }
          }}
        />
        <Select
          aria-label={t('task.column')}
          w={width}
          data={columns.map((column) => ({ value: String(column.id), label: column.name }))}
          value={columnId === null ? null : String(columnId)}
          allowDeselect={false}
          onChange={(value) => {
            if (value !== null && Number(value) !== columnId) {
              choose(Number(value));
            }
          }}
        />
      </Box>
    </Input.Wrapper>
  );
}
