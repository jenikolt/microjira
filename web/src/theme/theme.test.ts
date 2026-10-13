import { DEFAULT_THEME, mergeMantineTheme } from '@mantine/core';
import { describe, expect, it } from 'vitest';
import indexHtml from '../../index.html?raw';
import colorSchemeScript from '../../public/color-scheme.js?raw';
import { cssVariablesResolver, theme } from './theme';

const mergedTheme = mergeMantineTheme(DEFAULT_THEME, theme);

function mjKeys(variables: Record<string, string>): string[] {
  return Object.keys(variables).filter((name) => name.startsWith('--mj-'));
}

function runColorSchemeScript(options: { stored?: string; prefersDark?: boolean }): string | null {
  const attribute: Record<string, string> = {};
  const documentElement = {
    setAttribute: (name: string, value: string) => {
      attribute[name] = value;
    },
  };
  const sandboxWindow = {
    localStorage: {
      getItem: (key: string) =>
        key === 'mantine-color-scheme-value' ? (options.stored ?? null) : null,
    },
    matchMedia: (query: string) => ({ matches: options.prefersDark === true, media: query }),
  };

  new Function('window', 'document', colorSchemeScript)(sandboxWindow, { documentElement });

  return attribute['data-mantine-color-scheme'] ?? null;
}

describe('app color variables', () => {
  it('app color variables', () => {
    const resolved = cssVariablesResolver(mergedTheme);
    const light = resolved.light as Record<string, string>;
    const dark = resolved.dark as Record<string, string>;
    const lightKeys = mjKeys(light);
    const darkKeys = mjKeys(dark);

    expect(resolved.variables).toEqual({});
    expect(lightKeys).toHaveLength(16);
    expect(darkKeys).toEqual(lightKeys);
    expect(light['--mj-overdue']).toBe('#fa5252');
    expect(dark['--mj-overdue']).toBe('#ff6b6b');
    expect(dark['--mj-overdue-bg']).toBe('rgba(255, 107, 107, 0.15)');
    expect(dark['--mj-card-hover']).toBe('#3b3b3b');
    expect(mergedTheme.other.sidebarWidth).toBe(240);
    expect(mergedTheme.other.pagePaddingMobile).toBe(16);
    expect(mergedTheme.defaultRadius).toBe('md');
  });
});

describe('color scheme without inline script', () => {
  it('color scheme without inline script', () => {
    expect(indexHtml).toContain('<script src="/color-scheme.js"></script>');

    const scriptTags = indexHtml.match(/<script\b[^>]*>/g) ?? [];
    expect(scriptTags.length).toBeGreaterThan(1);
    for (const tag of scriptTags) {
      expect(tag).toContain('src=');
    }

    expect(runColorSchemeScript({ stored: 'dark' })).toBe('dark');
    expect(runColorSchemeScript({ stored: 'light' })).toBe('light');
    expect(runColorSchemeScript({ stored: 'auto', prefersDark: true })).toBe('dark');
    expect(runColorSchemeScript({})).toBe('light');
  });
});
