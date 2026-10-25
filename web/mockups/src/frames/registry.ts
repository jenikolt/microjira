import { agendaFrames } from './agenda.ts';
import { archiveFrames } from './archive.ts';
import { boardFrames } from './board.ts';
import { boardMenuFrames } from './board-menus.ts';
import { loginFrames } from './login.ts';
import { pilotFrames } from './pilot.ts';
import { planFrames } from './plan.ts';
import { projectFrames } from './projects.ts';
import { settingsFrames } from './settings.ts';
import { shellFrames } from './shell.ts';
import { statsFrames } from './stats.ts';
import { taskModalFrames } from './task-modal.ts';
import { timesheetFrames } from './timesheet.ts';
import type { FrameDef, PlayStep, VariantKey } from './types.ts';

/**
 * Every registered frame in brief §13 order (`registry.test.ts` checks the
 * order against the `docs/design/README.md` frame table). The two-digit ID
 * prefix follows that order, so the lists are sorted by ID. Tasks 063 and 064
 * add the other v1 frames, 045–050 the planned ones.
 */
export const frames: FrameDef[] = [
  ...pilotFrames,
  ...loginFrames,
  ...agendaFrames,
  ...planFrames,
  ...boardFrames,
  ...boardMenuFrames,
  ...projectFrames,
  ...shellFrames,
  ...taskModalFrames,
  ...archiveFrames,
  ...timesheetFrames,
  ...statsFrames,
  ...settingsFrames,
].sort((a, b) => (a.id < b.id ? -1 : a.id > b.id ? 1 : 0));

/** The view of one variant: device, color scheme and viewport. */
export interface VariantSpec {
  key: VariantKey;
  device: 'D' | 'M';
  scheme: 'light' | 'dark';
  width: number;
  height: number;
  /** The URL form of the key: `d-light`, `d-dark`, `m-light`, `m-dark`. */
  slug: string;
}

/** The four variants in gallery column order (brief §13). */
export const variants: VariantSpec[] = [
  { key: 'D/L', device: 'D', scheme: 'light', width: 1440, height: 900, slug: 'd-light' },
  { key: 'D/D', device: 'D', scheme: 'dark', width: 1440, height: 900, slug: 'd-dark' },
  { key: 'M/L', device: 'M', scheme: 'light', width: 390, height: 844, slug: 'm-light' },
  { key: 'M/D', device: 'M', scheme: 'dark', width: 390, height: 844, slug: 'm-dark' },
];

/** The default browser time zone of a frame: the seed `now` is Europe/Moscow. */
export const defaultTimeZone = 'Europe/Moscow';

export function findFrame(id: string): FrameDef | undefined {
  return frames.find((frame) => frame.id === id);
}

export function variantSpec(key: VariantKey): VariantSpec {
  const spec = variants.find((variant) => variant.key === key);
  if (spec === undefined) {
    throw new Error(`unknown variant ${key}`);
  }
  return spec;
}

export function variantFromSlug(slug: string): VariantSpec | undefined {
  return variants.find((variant) => variant.slug === slug);
}

/** The play steps of one variant: the steps without a `device` and those of its device. */
export function variantPlay(frame: FrameDef, key: VariantKey): PlayStep[] {
  const device = variantSpec(key).device;
  return (frame.play ?? []).filter((step) => step.device === undefined || step.device === device);
}

/** The frame name of brief §14: `<ID> <D|M> <light|dark>`; also the PNG name. */
export function frameName(id: string, key: VariantKey): string {
  const spec = variantSpec(key);
  return `${id} ${spec.device} ${spec.scheme}`;
}

/** The frame page URL of one variant, relative to the mockup app root. */
export function frameUrl(id: string, key: VariantKey, options: { play?: boolean } = {}): string {
  const params = new URLSearchParams({ frame: id, variant: variantSpec(key).slug });
  if (options.play === false) {
    params.set('play', '0');
  }
  return `frame.html?${params.toString()}`;
}
