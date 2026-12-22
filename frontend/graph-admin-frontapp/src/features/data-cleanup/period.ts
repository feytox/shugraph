import dayjs from 'dayjs';
import customParseFormat from 'dayjs/plugin/customParseFormat';
import utc from 'dayjs/plugin/utc';
import type { CleanupDataInputBody, DataCleanupOutputBody } from '@/api/client';

dayjs.extend(utc);
dayjs.extend(customParseFormat);

const PICKER_DATE_FORMAT = 'YYYY-MM-DD';
const PICKER_DATE_TIME_FORMATS = ['YYYY-MM-DD HH:mm:ss', 'YYYY-MM-DD HH:mm'];
const DISPLAY_DATE_TIME_FORMAT = 'DD.MM.YYYY HH:mm';

export const INVALID_PERIOD_ERROR = 'Начало периода должно быть раньше конца';

const ruPluralRules = new Intl.PluralRules('ru-RU');

type PluralForms = {
  one: string;
  few: string;
  many: string;
};

const GROUP_FORMS: PluralForms = {
  one: 'группа',
  few: 'группы',
  many: 'групп',
};

const EVENT_FORMS: PluralForms = {
  one: 'событие',
  few: 'события',
  many: 'событий',
};

export function parsePickerUtc(value: string | null): dayjs.Dayjs | null {
  if (!value) {
    return null;
  }

  for (const format of PICKER_DATE_TIME_FORMATS) {
    const parsed = dayjs.utc(value, format, true);
    if (parsed.isValid()) {
      return parsed;
    }
  }

  return null;
}

export function todayUtc(): string {
  return dayjs.utc().format(PICKER_DATE_FORMAT);
}

export function formatPickerValueUtc(value: string): string {
  const parsed = parsePickerUtc(value);
  return parsed ? parsed.format(DISPLAY_DATE_TIME_FORMAT) : '';
}

export type PeriodValidation =
  | { valid: true; error: null; payload: CleanupDataInputBody }
  | { valid: false; error: string | null; payload: null };

export function validateCleanupPeriod(
  allPeriod: boolean,
  from: string | null,
  to: string | null
): PeriodValidation {
  if (allPeriod) {
    return { valid: true, error: null, payload: {} };
  }

  const fromUtc = parsePickerUtc(from);
  const toUtc = parsePickerUtc(to);

  if (!fromUtc && !toUtc) {
    return { valid: false, error: null, payload: null };
  }

  if (fromUtc && toUtc && !fromUtc.isBefore(toUtc)) {
    return { valid: false, error: INVALID_PERIOD_ERROR, payload: null };
  }

  const payload: CleanupDataInputBody = {};
  if (fromUtc) {
    payload.from = fromUtc.toISOString();
  }
  if (toUtc) {
    payload.to = toUtc.toISOString();
  }

  return { valid: true, error: null, payload };
}

export function formatCleanupPeriodLabel(
  allPeriod: boolean,
  from: string | null,
  to: string | null
): string {
  if (allPeriod) {
    return 'Весь период';
  }

  const fromUtc = parsePickerUtc(from);
  const toUtc = parsePickerUtc(to);

  if (fromUtc && toUtc) {
    return `с ${fromUtc.format(DISPLAY_DATE_TIME_FORMAT)} UTC по ${toUtc.format(DISPLAY_DATE_TIME_FORMAT)} UTC`;
  }

  if (fromUtc) {
    return `с ${fromUtc.format(DISPLAY_DATE_TIME_FORMAT)} UTC`;
  }

  if (toUtc) {
    return `по ${toUtc.format(DISPLAY_DATE_TIME_FORMAT)} UTC`;
  }

  return 'Весь период';
}

function pluralizeRu(count: number, forms: PluralForms): string {
  const rule = ruPluralRules.select(Math.abs(count));
  if (rule === 'one') {
    return `${count} ${forms.one}`;
  }
  if (rule === 'few') {
    return `${count} ${forms.few}`;
  }
  return `${count} ${forms.many}`;
}

export function formatDeletedSummary(result: DataCleanupOutputBody): string {
  return `Удалено: ${pluralizeRu(result.deleted_groups, GROUP_FORMS)}, ${pluralizeRu(result.deleted_events, EVENT_FORMS)}`;
}
