export type PluralForms = readonly [one: string, few: string, many: string];

const pluralRules = new Intl.PluralRules('ru');

/** The Russian form of `n`: `one` for 1 and 21, `few` for 2 and 22, `many` for 0, 5 and 11. */
export function plural(n: number, forms: PluralForms): string {
  switch (pluralRules.select(n)) {
    case 'one':
      return forms[0];
    case 'few':
      return forms[1];
    default:
      return forms[2];
  }
}
