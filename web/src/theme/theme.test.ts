import { DEFAULT_THEME, mergeMantineTheme, rem } from '@mantine/core';
import { describe, expect, it } from 'vitest';
import indexHtml from '../../index.html?raw';
import colorSchemeScript from '../../public/color-scheme.js?raw';
import { ProjectColor } from '../api/gen/model';
import { motionVariables } from './motion';
import { projectColorVar } from './projectColor';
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

// Brief §3.2 and design README §2, transcribed by hand: the brief is the oracle, this is regression proof.
const glassLight = {
  '--mantine-color-body': '#FFFFFFB8',
  '--mantine-color-text': '#1D1D1F',
  '--mantine-color-dimmed': '#6E6E73',
  '--mantine-color-bright': '#000000',
  '--mantine-color-anchor': '#007AFF',
  '--mantine-color-error': '#FF3B30',
  '--mantine-color-blue-light': '#007AFF1F',
  '--mantine-color-red-light': '#FF3B301A',
  '--mantine-color-orange-light': '#FF95001F',
  '--mantine-color-orange-text': '#C93400',
  '--mantine-color-gray-light': '#7878801F',
  '--mantine-color-default-color': '#1D1D1F',
  '--mantine-color-default-hover': '#FFFFFFF2',
  '--mantine-color-placeholder': 'var(--mantine-color-dimmed)',
  '--mantine-color-default': 'var(--mj-input-bg)',
  '--mantine-color-default-border': 'var(--mj-input-border)',
  '--mantine-color-disabled': 'var(--mj-input-disabled-bg)',
  '--mantine-color-disabled-color': 'var(--mantine-color-dimmed)',
  '--mj-sidebar-bg': '#F5F5F7A6',
  '--mj-column-bg': '#FFFFFF52',
  '--mj-card-bg': '#FFFFFFD9',
  '--mj-border': '#0000001A',
  '--mj-border-hover': '#00000029',
  '--mj-hover': '#0000000A',
  '--mj-card-hover': '#FFFFFFF2',
  '--mj-active': '#00000012',
  '--mj-row-hover': '#FFFFFF80',
  '--mj-overdue': '#FF3B30',
  '--mj-overdue-bg': '#FF3B301A',
  '--mj-due-today': '#FF9500',
  '--mj-due-today-bg': '#FF95001F',
  '--mj-chip-bg': '#7878801F',
  '--mj-final': '#34C759',
  '--mj-completed-opacity': '0.6',
  '--mj-glass-edge': '#FFFFFFA6',
  '--mj-glass-shadow': '#1F26471F',
  '--mj-dropdown-bg': '#F6F6F8CC',
  '--mj-input-bg': '#FFFFFFCC',
  '--mj-input-border': '#0000001F',
  '--mj-input-disabled-bg': '#7878801A',
  '--mj-overlay': '#00000026',
  '--mj-switch-track': '#7878803D',
  '--mj-skeleton': '#7878801F',
  '--mj-progress-track': '#7878801F',
  '--mj-scroll-thumb': '#00000033',
  '--mj-wall-1': '#E8EEF8',
  '--mj-wall-2': '#EFEAF6',
  '--mj-wall-3': '#F6ECF0',
  '--mj-wall-4': '#E3EAF6',
  '--mj-wall-5': '#ECE9F5',
  '--mj-wall-6': '#F6EBE8',
  '--mj-wall-7': '#E4EFF3',
  '--mj-wall-8': '#EAE8F6',
  '--mj-wall-9': '#F6F0E6',
  '--mj-dot-blue': '#007AFF',
  '--mj-dot-cyan': '#32ADE6',
  '--mj-dot-teal': '#30B0C7',
  '--mj-dot-green': '#34C759',
  '--mj-dot-yellow': '#FFCC00',
  '--mj-dot-orange': '#FF9500',
  '--mj-dot-red': '#FF3B30',
  '--mj-dot-grape': '#AF52DE',
  // Phase E: brief 3.2 `--mj-chart-*`, README §2 rows `chart-1` … `chart-none`.
  '--mj-chart-1': '#2A78D6',
  '--mj-chart-2': '#EB6834',
  '--mj-chart-3': '#1BAF7A',
  '--mj-chart-4': '#EDA100',
  '--mj-chart-5': '#E87BA4',
  '--mj-chart-6': '#6250D6',
  '--mj-chart-other': '#8E8E93',
  '--mj-chart-none': '#AEAEB2',
};

const glassDark = {
  '--mantine-color-body': '#1C1C1EB3',
  '--mantine-color-text': '#F5F5F7',
  '--mantine-color-dimmed': '#98989D',
  '--mantine-color-bright': '#FFFFFF',
  '--mantine-color-anchor': '#409CFF',
  '--mantine-color-error': '#FF453A',
  '--mantine-color-blue-filled-hover': '#409CFF',
  '--mantine-color-blue-light': '#0A84FF33',
  '--mantine-color-red-light': '#FF453A2E',
  '--mantine-color-orange-light': '#FF9F0A2E',
  '--mantine-color-orange-text': '#FF9F0A',
  '--mantine-color-gray-light': '#7878803D',
  '--mantine-color-default-color': '#F5F5F7',
  '--mantine-color-default-hover': '#FFFFFF1F',
  '--mantine-color-placeholder': 'var(--mantine-color-dimmed)',
  '--mantine-color-default': 'var(--mj-input-bg)',
  '--mantine-color-default-border': 'var(--mj-input-border)',
  '--mantine-color-disabled': 'var(--mj-input-disabled-bg)',
  '--mantine-color-disabled-color': 'var(--mantine-color-dimmed)',
  '--mj-sidebar-bg': '#2C2C2E99',
  '--mj-column-bg': '#FFFFFF0D',
  '--mj-card-bg': '#3A3A3CB3',
  '--mj-border': '#FFFFFF1A',
  '--mj-border-hover': '#FFFFFF2E',
  '--mj-hover': '#FFFFFF12',
  '--mj-card-hover': '#48484ACC',
  '--mj-active': '#FFFFFF1F',
  '--mj-row-hover': '#FFFFFF0D',
  '--mj-overdue': '#FF453A',
  '--mj-overdue-bg': '#FF453A2E',
  '--mj-due-today': '#FF9F0A',
  '--mj-due-today-bg': '#FF9F0A2E',
  '--mj-chip-bg': '#7878803D',
  '--mj-final': '#30D158',
  '--mj-completed-opacity': '0.6',
  '--mj-glass-edge': '#FFFFFF1F',
  '--mj-glass-shadow': '#00000073',
  '--mj-dropdown-bg': '#2C2C2EC7',
  '--mj-input-bg': '#FFFFFF14',
  '--mj-input-border': '#FFFFFF1F',
  '--mj-input-disabled-bg': '#FFFFFF0A',
  '--mj-overlay': '#00000066',
  '--mj-switch-track': '#78788052',
  '--mj-skeleton': '#FFFFFF14',
  '--mj-progress-track': '#FFFFFF1A',
  '--mj-scroll-thumb': '#FFFFFF40',
  '--mj-wall-1': '#15171E',
  '--mj-wall-2': '#1A1720',
  '--mj-wall-3': '#1D161C',
  '--mj-wall-4': '#161A24',
  '--mj-wall-5': '#1A1924',
  '--mj-wall-6': '#1F181D',
  '--mj-wall-7': '#151B20',
  '--mj-wall-8': '#191722',
  '--mj-wall-9': '#1C1719',
  '--mj-dot-blue': '#0A84FF',
  '--mj-dot-cyan': '#64D2FF',
  '--mj-dot-teal': '#40CBE0',
  '--mj-dot-green': '#30D158',
  '--mj-dot-yellow': '#FFD60A',
  '--mj-dot-orange': '#FF9F0A',
  '--mj-dot-red': '#FF453A',
  '--mj-dot-grape': '#BF5AF2',
  // Phase E: brief 3.2 `--mj-chart-*`, README §2 rows `chart-1` … `chart-none`.
  '--mj-chart-1': '#3987E5',
  '--mj-chart-2': '#D95926',
  '--mj-chart-3': '#199E70',
  '--mj-chart-4': '#C98500',
  '--mj-chart-5': '#D55181',
  '--mj-chart-6': '#9085E9',
  '--mj-chart-other': '#8E8E93',
  '--mj-chart-none': '#636366',
};

describe('app color variables', () => {
  it('app color variables', () => {
    const resolved = cssVariablesResolver(mergedTheme);
    const light = resolved.light as Record<string, string>;
    const dark = resolved.dark as Record<string, string>;

    // The scheme-independent variables are the motion timings (041).
    expect(resolved.variables).toEqual(motionVariables);
    expect(light).toEqual(glassLight);
    expect(dark).toEqual(glassDark);
    expect(mjKeys(dark)).toEqual(mjKeys(light));
  });
});

describe('glass theme keys', () => {
  it('glass theme keys', () => {
    expect(mergedTheme.radius).toEqual({
      xs: rem(4),
      sm: rem(6),
      md: rem(8),
      lg: rem(10),
      xl: rem(14),
    });
    expect(mergedTheme.defaultRadius).toBe('lg');
    expect(mergedTheme.black).toBe('#1D1D1F');
    expect(mergedTheme.white).toBe('#ffffff');
    expect(mergedTheme.primaryColor).toBe('blue');
    expect(mergedTheme.primaryShade).toEqual({ light: 6, dark: 5 });

    const { blue, red, orange, green } = mergedTheme.colors;
    expect([blue[4], blue[5], blue[6], blue[7]]).toEqual([
      '#409CFF',
      '#0A84FF',
      '#007AFF',
      '#0066D6',
    ]);
    expect([red[5], red[6]]).toEqual(['#FF453A', '#FF3B30']);
    expect([orange[5], orange[6]]).toEqual(['#FF9F0A', '#FF9500']);
    expect([green[5], green[6]]).toEqual(['#30D158', '#34C759']);
    // The other shades and palettes keep Mantine's defaults (brief §3.1).
    expect(blue[0]).toBe(DEFAULT_THEME.colors.blue[0]);
    expect(red[9]).toBe(DEFAULT_THEME.colors.red[9]);
    expect(mergedTheme.colors.teal).toEqual(DEFAULT_THEME.colors.teal);

    expect(mergedTheme.other.sidebarWidth).toBe(240);
    expect(mergedTheme.other.pagePaddingMobile).toBe(16);
  });
});

describe('project color helper', () => {
  it('project color helper', () => {
    for (const color of Object.values(ProjectColor)) {
      expect(projectColorVar(color)).toBe(`var(--mj-dot-${color})`);
      expect(glassLight).toHaveProperty(`--mj-dot-${color}`);
    }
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
