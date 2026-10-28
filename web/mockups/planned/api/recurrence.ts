import type { IsoWeekday } from '@product/api/gen/model';

/*
 * The planned Recurrence types of phase P (ADR 0008, task 048): the
 * `docs/spec/api-planned.md` blocks P/1 to P/4 in the shape orval generates
 * them. The web task of phase P gets them from `api/openapi.yaml`
 * (`web/src/api/gen`) and drops this file.
 */

/** Block P/1 `RecurrenceKind`. */
export type RecurrenceKind = 'daily' | 'weekdays' | 'monthly' | 'after_completion';

/** Block P/1 `Recurrence`. */
export interface Recurrence {
  kind: RecurrenceKind;
  /** Ascending; empty for every kind but `weekdays`. */
  weekdays: IsoWeekday[];
  /** The N of `after_completion`, 1 to 365; `null` for every other kind. */
  intervalDays: number | null;
}

/** Block P/2: the planned field of `Task`; `null` = no Recurrence. */
export interface RecurrenceField {
  recurrence?: Recurrence | null;
}

/** Block P/3: the planned field of `Card`. */
export interface RecurrenceCardField {
  hasRecurrence?: boolean;
}
