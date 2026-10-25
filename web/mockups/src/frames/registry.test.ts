import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';
import { frames } from './registry.ts';
import type { VariantKey } from './types.ts';

/**
 * The README guard of the frame registry (task 044): every registered frame is
 * a row of the `docs/design/README.md` frame table, in the table's order, with
 * only the variants its Files column lists.
 */

const readme = readFileSync(
  resolve(dirname(fileURLToPath(import.meta.url)), '../../../../docs/design/README.md'),
  'utf8',
);

const fileVariants: Record<string, VariantKey> = {
  'desktop.light': 'D/L',
  'desktop.dark': 'D/D',
  'mobile.light': 'M/L',
  'mobile.dark': 'M/D',
};

interface TableRow {
  id: string;
  /** `null` for a design-only row, whose Files column names no variant. */
  variants: VariantKey[] | null;
}

/** The rows of section «1. Frames»: `| ID | Files | … |`. */
function frameTable(text: string): TableRow[] {
  const section = text.split(/^## /m).find((part) => part.startsWith('1. Frames'));
  if (section === undefined) {
    throw new Error('docs/design/README.md has no section «1. Frames»');
  }

  return section
    .split('\n')
    .map((line) => line.split('|').map((cell) => cell.trim()))
    .filter((cells) => /^\d{2}-[a-z0-9-]+$/.test(cells[1] ?? ''))
    .map((cells) => {
      const files = cells[2] ?? '';
      if (files === 'design-only') {
        return { id: cells[1] ?? '', variants: null };
      }
      return {
        id: cells[1] ?? '',
        variants: files.split(',').map((file) => {
          const key = fileVariants[file.trim()];
          if (key === undefined) {
            throw new Error(`unknown Files entry "${file.trim()}" in row ${cells[1]}`);
          }
          return key;
        }),
      };
    });
}

const table = frameTable(readme);

describe('frame registry', () => {
  it('reads the README frame table', () => {
    expect(table.length).toBeGreaterThan(40);
  });

  it('registers each ID once', () => {
    const ids = frames.map((frame) => frame.id);
    expect(new Set(ids).size).toBe(ids.length);
  });

  it('registers only IDs of the README frame table, in its order', () => {
    const tableIds = table.map((row) => row.id);
    const positions = frames.map((frame) => tableIds.indexOf(frame.id));

    expect(frames.filter((frame) => !tableIds.includes(frame.id)).map((frame) => frame.id)).toEqual(
      [],
    );
    expect(positions).toEqual([...positions].sort((a, b) => a - b));
  });

  it('registers only the variants of the Files column', () => {
    for (const frame of frames) {
      const row = table.find((item) => item.id === frame.id);
      const allowed = row?.variants;

      expect(new Set(frame.variants).size, frame.id).toBe(frame.variants.length);
      expect(frame.variants.length, frame.id).toBeGreaterThan(0);

      if (allowed !== null && allowed !== undefined) {
        expect(
          frame.variants.filter((key) => !allowed.includes(key)),
          `${frame.id}: variants outside Files`,
        ).toEqual([]);
      }
    }
  });
});
