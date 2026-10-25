import {
  format,
  type MessagePaths,
  type MessageKey as ProductMessageKey,
  t as productT,
} from '@product/i18n/t';
import type { Dictionary } from './ru';

/**
 * The planned `t` (ADR 0008): the keys of the planned dictionary `./ru` type
 * check here. The lookup stays the product one: in the mockup build its `./ru`
 * resolves to the planned dictionary, so a planned key is found at run time.
 */

export { format, type MessagePaths };

export type MessageKey = MessagePaths<Dictionary>;

export function t(key: MessageKey, params: Record<string, string | number> = {}): string {
  return productT(key as ProductMessageKey, params);
}
