import type { PluralForms } from './plural';
import { type Dictionary, ru } from './ru';

/** Dotted paths of every string leaf; plural tuples and other arrays are not message keys. */
type MessagePaths<Part, Prefix extends string = ''> = {
  [K in keyof Part & string]: Part[K] extends string
    ? `${Prefix}${K}`
    : Part[K] extends PluralForms
      ? never
      : Part[K] extends readonly unknown[]
        ? never
        : MessagePaths<Part[K], `${Prefix}${K}.`>;
}[keyof Part & string];

export type MessageKey = MessagePaths<Dictionary>;

/** Replaces every `{name}` that has a parameter and keeps the others unchanged. */
export function format(template: string, params: Record<string, string | number> = {}): string {
  return template.replace(/\{(\w+)\}/g, (placeholder, name: string) =>
    Object.hasOwn(params, name) ? String(params[name]) : placeholder,
  );
}

function lookup(key: string): unknown {
  let node: unknown = ru;
  for (const part of key.split('.')) {
    if (typeof node !== 'object' || node === null || !Object.hasOwn(node, part)) {
      return undefined;
    }
    node = (node as Record<string, unknown>)[part];
  }
  return node;
}

export function t(key: MessageKey, params: Record<string, string | number> = {}): string {
  const template = lookup(key);
  if (typeof template !== 'string') {
    throw new Error(`i18n: missing key ${key}`);
  }
  return format(template, params);
}
