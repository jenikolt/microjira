import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderWithProviders } from '../../test/render';
import { PlanPicker, planPresets } from './PlanPicker';

/** The reference `now` of brief 7.7: Wed 2026-10-14 11:00 Europe/Moscow. */
const NOW = 1791964800000;

describe('planPresets', () => {
  it('are the deadline presets without a week from today', () => {
    // brief 8.6: today, tomorrow, the next Monday and the clearing «Убрать».
    expect(planPresets('Europe/Moscow', NOW)).toEqual([
      { value: '2026-10-14', label: 'Сегодня' },
      { value: '2026-10-15', label: 'Завтра' },
      { value: '2026-10-19', label: 'Понедельник' },
      { value: null, label: 'Убрать' },
    ]);
  });

  it('follow the local date of the time zone', () => {
    // 2026-10-14 23:30 in Moscow is still the 14th there and the 15th in Tokyo
    // (Thu): the next Monday is the 19th from both.
    const lateEvening = Date.UTC(2026, 9, 14, 20, 30);

    expect(planPresets('Asia/Tokyo', lateEvening).map((preset) => preset.value)).toEqual([
      '2026-10-15',
      '2026-10-16',
      '2026-10-19',
      null,
    ]);
  });
});

describe('PlanPicker', () => {
  it('hands a preset and a day to onPick', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    vi.setSystemTime(NOW);

    try {
      const user = userEvent.setup({ delay: null });
      const onPick = vi.fn();

      // No Owner time zone provider: the picker reads the default zone of the
      // tests, Europe/Moscow.
      renderWithProviders(<PlanPicker value="2026-10-16" onPick={onPick} />);

      // A past day is off, today is on (P-24).
      expect(screen.getByRole('button', { name: /^13 \S+ 2026$/ })).toHaveAttribute(
        'data-disabled',
      );

      await user.click(screen.getByRole('button', { name: 'Завтра' }));
      await user.click(screen.getByRole('button', { name: /^20 \S+ 2026$/ }));
      await user.click(screen.getByRole('button', { name: 'Убрать' }));

      expect(onPick.mock.calls).toEqual([['2026-10-15'], ['2026-10-20'], [null]]);
    } finally {
      vi.useRealTimers();
    }
  });
});
