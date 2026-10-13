import { describe, expect, it } from 'vitest';
import { findViolations, isChecked } from './check-cyrillic.mjs';

describe('isChecked', () => {
  it('selects files per A-14.9', () => {
    expect(isChecked('src/main.tsx')).toBe(true);
    expect(isChecked('src/theme/theme.test.ts')).toBe(true);
    expect(isChecked('src/i18n/ru.ts')).toBe(false);
    expect(isChecked('src/i18n/t.ts')).toBe(false);
    expect(isChecked('src/components/AppShell/AppLayout.test.tsx')).toBe(false);
    expect(isChecked('scripts/check-cyrillic.mjs')).toBe(false);
    expect(isChecked('index.html')).toBe(false);
    expect(isChecked('src\\main.tsx')).toBe(true);
  });
});

describe('findViolations', () => {
  it('reports line and column', () => {
    const text = ['const a = 1;', "const b = 'Сроки';", 'const c = 2;', "const d = 'x'; // Ж"].join(
      '\n',
    );

    expect(findViolations('src/a.ts', text)).toEqual([
      { path: 'src/a.ts', line: 2, column: 12 },
      { path: 'src/a.ts', line: 4, column: 19 },
    ]);
  });

  it('reports nothing for text without Cyrillic', () => {
    expect(findViolations('src/a.ts', 'const a = 1;\n')).toEqual([]);
  });
});
