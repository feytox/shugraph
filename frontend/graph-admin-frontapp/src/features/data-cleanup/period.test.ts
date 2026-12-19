import { describe, expect, it } from 'vitest';
import {
  formatCleanupPeriodLabel,
  formatDeletedSummary,
  formatPickerValueUtc,
  INVALID_PERIOD_ERROR,
  validateCleanupPeriod,
} from '@/features/data-cleanup/period';

describe('period UTC parsing, validation and formatting', () => {
  it('formats picker values in strict UTC without timezone or DST shift', () => {
    expect(formatPickerValueUtc('2026-03-08 02:30:00')).toBe('08.03.2026 02:30');
    expect(formatPickerValueUtc('2026-10-25 01:45:00')).toBe('25.10.2026 01:45');
    expect(formatPickerValueUtc('invalid')).toBe('');
  });

  it('disables cleanup when allPeriod is false and both bounds are empty', () => {
    expect(validateCleanupPeriod(false, null, null)).toEqual({
      valid: false,
      error: null,
      payload: null,
    });
  });

  it('allows allPeriod with empty payload even when stored bounds are invalid', () => {
    expect(validateCleanupPeriod(true, '2026-04-15 12:00:00', '2026-04-10 12:00:00')).toEqual({
      valid: true,
      error: null,
      payload: {},
    });
  });

  it('produces exact UTC ISO timestamps for closed and half-open intervals', () => {
    expect(validateCleanupPeriod(false, '2026-04-10 08:15:00', '2026-04-15 19:45:00')).toEqual({
      valid: true,
      error: null,
      payload: {
        from: '2026-04-10T08:15:00.000Z',
        to: '2026-04-15T19:45:00.000Z',
      },
    });

    expect(validateCleanupPeriod(false, '2026-04-10 08:15:00', null)).toEqual({
      valid: true,
      error: null,
      payload: {
        from: '2026-04-10T08:15:00.000Z',
      },
    });

    expect(validateCleanupPeriod(false, null, '2026-04-15 19:45:00')).toEqual({
      valid: true,
      error: null,
      payload: {
        to: '2026-04-15T19:45:00.000Z',
      },
    });
  });

  it('rejects equal or inverted period bounds', () => {
    expect(validateCleanupPeriod(false, '2026-04-10 12:00:00', '2026-04-10 12:00:00')).toEqual({
      valid: false,
      error: INVALID_PERIOD_ERROR,
      payload: null,
    });

    expect(validateCleanupPeriod(false, '2026-04-10 12:01:00', '2026-04-10 12:00:00')).toEqual({
      valid: false,
      error: INVALID_PERIOD_ERROR,
      payload: null,
    });
  });

  it('formats modal period labels in UTC for all modes', () => {
    expect(formatCleanupPeriodLabel(true, '2026-04-10 08:15:00', '2026-04-15 19:45:00')).toBe(
      'Весь период'
    );
    expect(formatCleanupPeriodLabel(false, '2026-04-10 08:15:00', '2026-04-15 19:45:00')).toBe(
      'с 10.04.2026 08:15 UTC по 15.04.2026 19:45 UTC'
    );
    expect(formatCleanupPeriodLabel(false, '2026-04-10 08:15:00', null)).toBe(
      'с 10.04.2026 08:15 UTC'
    );
    expect(formatCleanupPeriodLabel(false, null, '2026-04-15 19:45:00')).toBe(
      'по 15.04.2026 19:45 UTC'
    );
  });

  it('pluralizes deleted groups and events in Russian', () => {
    expect(formatDeletedSummary({ deleted_groups: 0, deleted_events: 0 })).toBe(
      'Удалено: 0 групп, 0 событий'
    );
    expect(formatDeletedSummary({ deleted_groups: 1, deleted_events: 1 })).toBe(
      'Удалено: 1 группа, 1 событие'
    );
    expect(formatDeletedSummary({ deleted_groups: 2, deleted_events: 4 })).toBe(
      'Удалено: 2 группы, 4 события'
    );
    expect(formatDeletedSummary({ deleted_groups: 5, deleted_events: 11 })).toBe(
      'Удалено: 5 групп, 11 событий'
    );
    expect(formatDeletedSummary({ deleted_groups: 21, deleted_events: 22 })).toBe(
      'Удалено: 21 группа, 22 события'
    );
  });
});
