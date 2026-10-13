import { describe, expect, it } from 'vitest';
import { formatDuration, parseDuration } from './duration';

describe('parses the P-9 grammar', () => {
  it('AC-8 reads minutes, h:mm, units and decimal hours', () => {
    const inputs = [
      '90',
      '1:30',
      '1ч 30м',
      '1h30m',
      '1,5ч',
      '1.5h',
      '1Ч 30М',
      '1H30M',
      '  90  ',
      '1ч\t30м',
      '2 ч 30 мин',
      '1ч 90м',
      '2 h 30 m',
      '45м',
      '2ч',
      '2h',
      '30m',
      '30 мин',
      '0',
      '0ч',
      '26:15',
      '0,25ч',
      '1.1h',
      '1.15h',
      '1,333ч',
      '007',
    ];
    expect(inputs.map(parseDuration)).toEqual([
      90, 90, 90, 90, 90, 90, 90, 90, 90, 90, 150, 150, 150, 45, 120, 120, 30, 30, 0, 0, 1575, 15,
      66, 69, 80, 7,
    ]);
  });

  it('AC-9 rejects other input', () => {
    const inputs = [
      '',
      '   ',
      'abc',
      '-30',
      '+30',
      '1:5',
      '1:60',
      ':30',
      '1.5',
      '1,5',
      ',5ч',
      '1.ч',
      '1,5м',
      '1.5ч 30м',
      '30м 1ч',
      '1ч30',
      '1 h 30',
      'ч',
      '1ч1ч',
      '1:30ч',
      '30min',
      '1d',
      '2 часа',
    ];
    expect(inputs.map(parseDuration)).toEqual(inputs.map(() => null));
  });
});

describe('formats durations', () => {
  it('AC-10 writes whole minutes and hours without days', () => {
    const minutes = [0, 1, 45, 59, 60, 90, 120, 150, 1440, 1575, 59940];
    expect(minutes.map(formatDuration)).toEqual([
      '0 мин',
      '1 мин',
      '45 мин',
      '59 мин',
      '1 ч',
      '1 ч 30 мин',
      '2 ч',
      '2 ч 30 мин',
      '24 ч',
      '26 ч 15 мин',
      '999 ч',
    ]);
  });

  it('AC-11 round trip', () => {
    const minutes = Array.from({ length: 1501 }, (_, index) => index);
    expect(minutes.map((value) => parseDuration(formatDuration(value)))).toEqual(minutes);
  });
});
