import type { Importance, Tag } from '../../api/gen/model';
import { plural } from '../../i18n/plural';
import { ru } from '../../i18n/ru';
import { format, type MessageKey, t } from '../../i18n/t';

/** The default Importance value `null` (none) in the SegmentedControl of brief 9.19. */
export const NO_IMPORTANCE = 'none';

/** The Importance labels of P-23, with the none label for no default (brief 9.19). */
export const IMPORTANCE_LABELS: Record<Importance | typeof NO_IMPORTANCE, MessageKey> = {
  none: 'settings.notifications.leadOff',
  low: 'task.importanceLow',
  normal: 'task.importanceNormal',
  high: 'task.importanceHigh',
};

/**
 * tagDetails is the details text of a Tag row (brief 10.5): `<label>: <value>`
 * for the default Importance and the incompatible Tags, joined with the
 * separator of the dictionary.
 */
export function tagDetails(tag: Tag, names: Map<number, string>): string {
  const parts: string[] = [];

  if (tag.defaultImportance !== null) {
    parts.push(
      t('settings.tags.detail', {
        label: t('settings.tags.defaultImportance'),
        value: t(IMPORTANCE_LABELS[tag.defaultImportance]),
      }),
    );
  }

  if (tag.incompatibleTagIds.length > 0) {
    parts.push(
      t('settings.tags.detail', {
        label: t('settings.tags.incompatible'),
        value: tag.incompatibleTagIds.map((id) => names.get(id) ?? '').join(', '),
      }),
    );
  }

  return parts.join(t('settings.tags.detailSeparator'));
}

/**
 * tagUseParts are the parts of the delete question of P-23, each in its
 * one/few/many form: the Tasks that have the Tag (`taskCount` counts Archived
 * Tasks too), then the Day rules that give it, then (phase D) the Cycle
 * mapping that uses it. A part with 0 is dropped, so a Tag is used when the
 * list is not empty, and an unused Tag is deleted at once.
 */
export function tagUseParts(tag: Tag): string[] {
  const parts: string[] = [];
  const dayRules = tag.dayRuleCount ?? 0;

  if (tag.taskCount > 0) {
    parts.push(format(plural(tag.taskCount, ru.settings.tags.deleteTasks), { n: tag.taskCount }));
  }

  if (dayRules > 0) {
    parts.push(format(plural(dayRules, ru.settings.tags.deleteDayRules), { n: dayRules }));
  }

  // `usedByCycle` is always sent; optional in the schema until the contract close.
  if (tag.usedByCycle ?? false) {
    parts.push(t('settings.tags.deleteCycle'));
  }

  return parts;
}

/**
 * tagUseText is the delete question of P-23 (brief 9.20): the parts, the last
 * one joined with `partsAnd`, the others with `partsComma`.
 */
export function tagUseText(tag: Tag, parts: string[] = tagUseParts(tag)): string {
  const rest = [...parts];
  const last = rest.pop() ?? '';
  const joined =
    rest.length === 0
      ? last
      : `${rest.join(t('settings.tags.partsComma'))}${t('settings.tags.partsAnd')}${last}`;

  return t('settings.tags.deleteText', { parts: joined });
}
