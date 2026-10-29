import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { Recurrence } from '../../api/gen/model';
import { renderWithProviders } from '../../test/render';
import { RecurrencePicker, recurrenceLabel } from './RecurrencePicker';

/** One Recurrence of block P/1 with the empty fields of its kind. */
function rule(kind: Recurrence['kind'], extra: Partial<Recurrence> = {}): Recurrence {
  return { kind, weekdays: [], intervalDays: null, ...extra };
}

describe('recurrenceLabel', () => {
  it('names every rule (P-27, brief 8.1)', () => {
    expect(recurrenceLabel(null)).toBe('Без повтора');
    expect(recurrenceLabel(rule('daily'))).toBe('Каждый день');
    expect(recurrenceLabel(rule('weekdays', { weekdays: [1, 3] }))).toBe('По дням недели');
    expect(recurrenceLabel(rule('monthly'))).toBe('Каждый месяц');
  });

  it('puts N of «Через N дней после выполнения» in its one/few/many form', () => {
    expect(recurrenceLabel(rule('after_completion', { intervalDays: 1 }))).toBe(
      'Через 1 день после выполнения',
    );
    expect(recurrenceLabel(rule('after_completion', { intervalDays: 2 }))).toBe(
      'Через 2 дня после выполнения',
    );
    expect(recurrenceLabel(rule('after_completion', { intervalDays: 5 }))).toBe(
      'Через 5 дней после выполнения',
    );
  });
});

describe('RecurrencePicker', () => {
  /** renderPicker renders the picker on `value` and answers its `onChange` spy. */
  function renderPicker(value: Recurrence | null) {
    const onChange = vi.fn<(recurrence: Recurrence | null) => void>();

    renderWithProviders(<RecurrencePicker value={value} onChange={onChange} />);

    return onChange;
  }

  it('checks the current rule, in the order of brief 8.7', () => {
    renderPicker(rule('monthly'));

    expect(screen.getAllByRole('radio').map((radio) => radio.getAttribute('value'))).toEqual([
      'none',
      'daily',
      'weekdays',
      'monthly',
      'after_completion',
    ]);
    expect(screen.getByRole('radio', { name: 'Каждый месяц' })).toBeChecked();
    // No weekday Chips and no N field while their rules are not checked.
    expect(screen.queryByRole('checkbox')).toBeNull();
    expect(screen.queryByRole('textbox', { name: 'Число дней' })).toBeNull();
  });

  it('saves «Каждый день», «Каждый месяц» and «Без повтора» at once', async () => {
    const user = userEvent.setup();
    const onChange = renderPicker(null);

    expect(screen.getByRole('radio', { name: 'Без повтора' })).toBeChecked();

    await user.click(screen.getByRole('radio', { name: 'Каждый месяц' }));

    expect(onChange).toHaveBeenLastCalledWith(rule('monthly'));

    await user.click(screen.getByRole('radio', { name: 'Каждый день' }));

    expect(onChange).toHaveBeenLastCalledWith(rule('daily'));

    await user.click(screen.getByRole('radio', { name: 'Без повтора' }));

    expect(onChange).toHaveBeenLastCalledWith(null);
    expect(onChange).toHaveBeenCalledTimes(3);
  });

  it('saves «По дням недели» only once a weekday is checked', async () => {
    const user = userEvent.setup();
    const onChange = renderPicker(rule('monthly'));

    await user.click(screen.getByRole('radio', { name: 'По дням недели' }));

    // brief 8.7: the Chips «Пн» … «Вс» appear; the Task keeps its old rule.
    expect(screen.getAllByRole('checkbox').map((chip) => chip.closest('div')?.textContent)).toEqual(
      ['Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб', 'Вс'],
    );
    expect(onChange).not.toHaveBeenCalled();

    await user.click(screen.getByRole('checkbox', { name: 'Пт' }));

    expect(onChange).toHaveBeenLastCalledWith(rule('weekdays', { weekdays: [5] }));

    // The checked weekdays go ascending, whatever the click order.
    await user.click(screen.getByRole('checkbox', { name: 'Пн' }));

    expect(onChange).toHaveBeenLastCalledWith(rule('weekdays', { weekdays: [1, 5] }));

    // Unchecking every weekday saves nothing: the server needs one (block P/1).
    await user.click(screen.getByRole('checkbox', { name: 'Пн' }));
    await user.click(screen.getByRole('checkbox', { name: 'Пт' }));

    expect(onChange).toHaveBeenCalledTimes(3);
    expect(onChange).toHaveBeenLastCalledWith(rule('weekdays', { weekdays: [5] }));
  });

  it('saves «Через N дней после выполнения» with N 1 first, then the typed N', async () => {
    const user = userEvent.setup();
    const onChange = renderPicker(null);

    await user.click(screen.getByRole('radio', { name: 'Через 1 день после выполнения' }));

    expect(onChange).toHaveBeenLastCalledWith(rule('after_completion', { intervalDays: 1 }));

    const days = screen.getByRole('textbox', { name: 'Число дней' });

    expect(days).toHaveValue('1');

    await user.clear(days);
    await user.type(days, '5');

    expect(onChange).toHaveBeenLastCalledWith(rule('after_completion', { intervalDays: 5 }));
    // The rule label follows N in its plural form.
    expect(screen.getByRole('radio', { name: 'Через 5 дней после выполнения' })).toBeChecked();

    // P-27, block P/1: N stays within 1 to 365.
    await user.clear(days);
    await user.type(days, '400');

    for (const [saved] of onChange.mock.calls) {
      expect(saved?.intervalDays).toBeGreaterThanOrEqual(1);
      expect(saved?.intervalDays).toBeLessThanOrEqual(365);
    }

    await user.clear(days);
    await user.type(days, '365');

    expect(onChange).toHaveBeenLastCalledWith(rule('after_completion', { intervalDays: 365 }));
  });
});
