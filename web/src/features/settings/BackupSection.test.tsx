import { screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { renderWithProviders } from '../../test/render';
import { BackupSection } from './BackupSection';

/** The Owner time zone of the component tests (brief §10.5). */
const MSK = 'Europe/Moscow';

/**
 * BackupSection renders the strings and the download link of brief §10.5
 * (AC-15); the reference moment is 2026-10-14T08:00:00Z, 11:00 in Moscow.
 */
describe('BackupSection', () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date('2026-10-14T08:00:00Z'));
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('shows the last copy and the download link', () => {
    const cases: Array<{ lastBackupAt: number | null; text: string }> = [
      { lastBackupAt: Date.parse('2026-10-14T00:00:00Z'), text: 'Последняя копия: сегодня, 03:00' },
      { lastBackupAt: Date.parse('2026-10-13T00:00:00Z'), text: 'Последняя копия: вчера, 03:00' },
      { lastBackupAt: Date.parse('2026-10-12T00:00:00Z'), text: 'Последняя копия: 12 окт., 03:00' },
      { lastBackupAt: null, text: 'Последняя копия: нет' },
    ];

    for (const { lastBackupAt, text } of cases) {
      const { unmount } = renderWithProviders(
        <BackupSection lastBackupAt={lastBackupAt} timeZone={MSK} />,
      );

      expect(screen.getByRole('heading', { name: 'Резервные копии' })).toBeInTheDocument();
      expect(screen.getByText(text)).toBeInTheDocument();

      const link = screen.getByRole('link', { name: 'Скачать архив' });
      expect(link).toHaveAttribute('href', '/api/v1/backup/archive');
      expect(link).toHaveAttribute('download');

      unmount();
    }
  });
});
