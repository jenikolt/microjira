import type { Tag } from '@product/api/gen/model';
import {
  tagUseParts as productTagUseParts,
  tagUseText as productTagUseText,
} from '@product/features/settings/tagUse';
import { plural } from '@product/i18n/plural';
import { ru } from '../../i18n/ru';
import { format } from '../../i18n/t';

/*
 * The planned delete question of a Tag (ADR 0008): the product parts of
 * `web/src` plus the phase C1 part of P-23 (task 047), the Day rules that give
 * the Tag («1 правиле дня»). The web task of phase C1 moves it.
 */

export * from '@product/features/settings/tagUse';

/** tagUseParts is the product list plus (phase C1) the Day rule part; 0 is dropped. */
export function tagUseParts(tag: Tag): string[] {
  const parts = productTagUseParts(tag);
  // Phase C1: the Day rules that give the Tag.
  const dayRules = tag.dayRuleCount ?? 0;

  if (dayRules > 0) {
    parts.push(format(plural(dayRules, ru.settings.tags.deleteDayRules), { n: dayRules }));
  }

  return parts;
}

/** tagUseText is the product question over the planned parts. */
export function tagUseText(tag: Tag, parts: string[] = tagUseParts(tag)): string {
  return productTagUseText(tag, parts);
}
