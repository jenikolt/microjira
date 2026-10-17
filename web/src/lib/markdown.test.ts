import { describe, expect, it } from 'vitest';
import { isAllowedLinkHref, normalizeMarkdown } from './markdown';

describe('markdown', () => {
  it('allowed link schemes', () => {
    // AC-2: the four schemes of P-10 pass, in any case.
    expect(isAllowedLinkHref('https://a.b')).toBe(true);
    expect(isAllowedLinkHref('HTTP://a.b')).toBe(true);
    expect(isAllowedLinkHref('mailto:a@b.c')).toBe(true);
    expect(isAllowedLinkHref('tel:+7')).toBe(true);

    // AC-2: everything else is rejected, including a missing value.
    expect(isAllowedLinkHref('javascript:alert(1)')).toBe(false);
    expect(isAllowedLinkHref('/tasks/1')).toBe(false);
    expect(isAllowedLinkHref('ftp://a.b')).toBe(false);
    expect(isAllowedLinkHref('')).toBe(false);
    expect(isAllowedLinkHref(undefined)).toBe(false);
  });

  it('normalize', () => {
    // AC-2: CRLF becomes LF and trailing newlines go away.
    expect(normalizeMarkdown('a\r\nb\n\n')).toBe('a\nb');
    expect(normalizeMarkdown('')).toBe('');
    expect(normalizeMarkdown('a\n\nb')).toBe('a\n\nb');
  });
});
