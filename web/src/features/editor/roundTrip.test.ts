import { Editor } from '@tiptap/core';
import { describe, expect, it } from 'vitest';
import { normalizeMarkdown } from '../../lib/markdown';
import { createEditorExtensions, serializeDescription } from './extensions';

/** Every committed fixture, as raw text (A-14.7: golden round-trip tests). */
const fixtures = import.meta.glob('./__fixtures__/*.md', {
  query: '?raw',
  import: 'default',
  eager: true,
}) as Record<string, string>;

const FIXTURE_DIR = './__fixtures__/';

function fixtureName(path: string): string {
  return path.slice(FIXTURE_DIR.length, -'.md'.length);
}

/** One parse → serialize pass of the Description editor over `markdown`. */
function roundTrip(markdown: string): string {
  const editor = new Editor({
    extensions: createEditorExtensions({ placeholder: '' }),
    content: markdown,
    contentType: 'markdown',
  });
  const output = serializeDescription(editor);
  editor.destroy();

  return output;
}

const names = Object.keys(fixtures)
  .filter((path) => !path.endsWith('.expected.md'))
  .map(fixtureName)
  .sort();

describe('round trip', () => {
  it('has every fixture', () => {
    expect(names.length).toBeGreaterThanOrEqual(21);
  });

  for (const name of names) {
    it(name, () => {
      const input = fixtures[`${FIXTURE_DIR}${name}.md`] ?? '';
      const accepted = fixtures[`${FIXTURE_DIR}${name}.expected.md`];
      const output = roundTrip(input);

      // AC-1: the output keeps the Description or its committed normalization.
      expect(output).toBe(normalizeMarkdown(accepted ?? input));
      // AC-1: and a second pass changes nothing, so nothing erodes on every save.
      expect(roundTrip(output)).toBe(output);
    });
  }
});
