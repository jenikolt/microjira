import {
  type ActionIconProps,
  type ChipProps,
  type CSSVariablesResolver,
  colorsTuple,
  createTheme,
  DEFAULT_THEME,
  type MantineTheme,
  type MantineThemeOverride,
  mergeThemeOverrides,
  rem,
} from '@mantine/core';
import { ChevronDown } from 'lucide-react';
import { createElement } from 'react';
import type { ProjectColor } from '../api/gen/model';
import { motionVariables, overlayTransitions } from './motion';

const fontFamily = "'Inter Variable', -apple-system, 'Segoe UI', Roboto, sans-serif";

/** The `other` keys the app frame reads. */
export interface AppFrameSizes {
  headerHeight: number;
  sidebarWidth: number;
  sidebarInset: number;
  drawerWidth: number;
}

declare module '@mantine/core' {
  interface MantineThemeOther extends AppFrameSizes {}
}

/** Brief §2 and §6: the glass of the desktop sidebar panel and the Drawer. */
export const SIDEBAR_GLASS = {
  '--glass-fill': 'var(--mj-sidebar-bg)',
  '--glass-blur': '30px',
  '--glass-shadow': '0 8px 24px var(--mj-glass-shadow)',
};

/** Brief §2, 6.1 and 6.2: the glass of the mobile header, of the scrolled desktop header (and the 030 search over it). */
export const HEADER_GLASS = {
  '--glass-fill': 'var(--mantine-color-body)',
  '--glass-blur': '24px',
  '--glass-shadow': 'none',
};

/** Brief §3.1: Mantine's default tuple with the Apple system colors at the shades Mantine reads. */
function palette(name: 'blue' | 'red' | 'orange' | 'green', shades: Record<number, string>) {
  const tuple = [...DEFAULT_THEME.colors[name]];
  for (const [shade, value] of Object.entries(shades)) {
    tuple[Number(shade)] = value;
  }

  return colorsTuple(tuple);
}

/** Brief §2: the shadow of every glass overlay (Menu, Popover, Modal). */
const OVERLAY_SHADOW = '0 24px 60px var(--mj-glass-shadow), 0 2px 6px rgba(0, 0, 0, 0.1)';

/** Brief §2: the glass of the Menu and Popover dropdowns (the Popover also carries Select). */
const DROPDOWN_GLASS = {
  '--glass-fill': 'var(--mj-dropdown-bg)',
  '--glass-blur': '40px',
  '--glass-shadow': OVERLAY_SHADOW,
};

const baseTheme = createTheme({
  fontFamily,
  headings: {
    fontFamily,
    fontWeight: '600',
    sizes: {
      h1: { fontSize: rem(20), lineHeight: '28px' },
      h2: { fontSize: rem(16), lineHeight: '24px' },
      h3: { fontSize: rem(14), lineHeight: '20px' },
    },
  },
  fontFamilyMonospace:
    'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, Liberation Mono, Courier New, monospace',
  fontSizes: {
    xs: rem(11),
    sm: rem(12),
    md: rem(13),
    lg: rem(15),
    xl: rem(18),
  },
  lineHeights: {
    xs: '16px',
    sm: '18px',
    md: '20px',
    lg: '22px',
    xl: '26px',
  },
  fontWeights: {
    regular: '400',
    medium: '500',
    bold: '600',
  },
  radius: {
    xs: rem(4),
    sm: rem(6),
    md: rem(8),
    lg: rem(10),
    xl: rem(14),
  },
  defaultRadius: 'lg',
  spacing: {
    xs: rem(10),
    sm: rem(12),
    md: rem(16),
    lg: rem(20),
    xl: rem(32),
  },
  breakpoints: {
    xs: '36em',
    sm: '48em',
    md: '62em',
    lg: '75em',
    xl: '88em',
  },
  colors: {
    blue: palette('blue', { 4: '#409CFF', 5: '#0A84FF', 6: '#007AFF', 7: '#0066D6' }),
    red: palette('red', { 5: '#FF453A', 6: '#FF3B30' }),
    orange: palette('orange', { 5: '#FF9F0A', 6: '#FF9500' }),
    green: palette('green', { 5: '#30D158', 6: '#34C759' }),
  },
  primaryColor: 'blue',
  primaryShade: { light: 6, dark: 5 },
  black: '#1D1D1F',
  white: '#ffffff',
  other: {
    sidebarWidth: 240,
    sidebarInset: 8,
    headerHeight: 48,
    drawerWidth: 232,
    columnWidth: 300,
    columnGap: 12,
    cardGap: 6,
    cardPadding: '8px 10px',
    cardTitleLines: 3,
    taskModalWidth: 960,
    taskModalSidebarWidth: 320,
    listMaxWidth: 960,
    settingsMaxWidth: 640,
    pagePadding: 24,
    pagePaddingMobile: 16,
    boardPadding: 16,
  },
  components: {
    // 042: the description and the error are 11/16 (fontSizes xs / lineHeights xs,
    // frame 80); Mantine's line height of 1.2 packs two lines 3 px tighter each.
    InputWrapper: {
      styles: {
        description: { lineHeight: 'var(--mantine-line-height-xs)' },
        error: { lineHeight: 'var(--mantine-line-height-xs)' },
      },
      vars: () => ({
        label: {},
        description: { '--input-description-size': 'var(--mantine-font-size-xs)' },
        error: { '--input-error-size': 'var(--mantine-font-size-xs)' },
        success: {},
      }),
    },
    // Brief §3.1 and 7.1: the outline filter Chip is a pill with no fill over
    // the glass, unchecked border `--mj-input-border`; the rules are `mj-chip`
    // in global.css. A filled Chip keeps Mantine's checked fill.
    Chip: {
      defaultProps: { radius: 'xl' },
      classNames: (_theme: MantineTheme, props: ChipProps) => ({
        label: props.variant === 'outline' ? 'mj-chip' : '',
      }),
      vars: () => ({ root: { '--chip-padding': rem(16) } }),
    },
    // Brief §3.1 and 3.2: radius sm and the translucent `--mj-skeleton` fill
    // (rules `mj-skeleton` in global.css).
    Skeleton: {
      defaultProps: { radius: 'sm' },
      classNames: { root: 'mj-skeleton' },
    },
    NavLink: {
      classNames: { root: 'mj-nav', section: 'mj-nav-section' },
      styles: {
        root: { padding: '6px 8px', borderRadius: 'var(--mantine-radius-lg)' },
        label: {
          fontSize: 'var(--mantine-font-size-md)',
          lineHeight: 'var(--mantine-line-height-md)',
          fontWeight: 500,
        },
      },
      vars: () => ({
        root: {
          '--nl-bg': 'var(--mj-active)',
          '--nl-hover': 'var(--mj-active)',
          '--nl-color': 'var(--mantine-color-text)',
        },
        children: {},
      }),
    },
    // Brief §2, §3.1, §8, §9 (040): every overlay is glass, set here only.
    // Mantine's sticky Modal header paints the body color, a second layer on
    // the translucent content, so it is transparent.
    Modal: {
      defaultProps: { radius: 'xl' },
      classNames: { content: 'mj-glass' },
      styles: {
        content: {
          '--glass-fill': 'var(--mantine-color-body)',
          '--glass-blur': '40px',
          '--glass-shadow': OVERLAY_SHADOW,
        },
        header: { backgroundColor: 'transparent' },
        title: { fontSize: rem(16), lineHeight: '24px', fontWeight: 600 },
        overlay: { '--overlay-bg': 'var(--mj-overlay)' },
      },
    },
    // `mj-pop` (global.css) puts the transform origin of the pop (041) at the
    // anchor corner of the placement.
    Menu: {
      defaultProps: { radius: 'lg' },
      classNames: { dropdown: 'mj-glass mj-glass-layer mj-pop' },
      styles: {
        dropdown: { ...DROPDOWN_GLASS, padding: 4 },
        item: {
          minHeight: rem(32),
          padding: '0 10px',
          borderRadius: 'var(--mantine-radius-sm)',
          '--menu-item-hover': 'var(--mj-hover)',
        },
        label: { padding: '6px 10px' },
        divider: { borderColor: 'var(--mj-border)' },
      },
    },
    Popover: {
      defaultProps: { radius: 'xl' },
      classNames: { dropdown: 'mj-glass mj-pop' },
      styles: { dropdown: DROPDOWN_GLASS },
    },
    // Select passes its own static selector to Combobox, so `Combobox` here
    // would never reach it; its dropdown is the theme Popover above.
    // 042: the frames (30, 58, 59, 70, 71, 80) draw a Lucide chevron-down;
    // Mantine 9's own chevron is an up-down pair. The section stays dimmed.
    Select: {
      defaultProps: { rightSection: createElement(ChevronDown, { size: 16 }) },
      classNames: { option: 'mj-option' },
    },
    // Brief 3.1: Mantine's root is an opaque gray.1 / dark.8 block and its
    // indicator white / dark.5, holes in the glass (section 2).
    SegmentedControl: {
      defaultProps: { radius: 'lg' },
      styles: {
        root: { backgroundColor: 'var(--mj-chip-bg)' },
        indicator: { borderRadius: 'var(--mantine-radius-md)' },
      },
      vars: () => ({
        root: {
          '--sc-color': 'var(--mj-card-bg)',
          '--sc-shadow': '0 1px 2px rgba(0, 0, 0, 0.06)',
        },
      }),
    },
    // Brief 3.1 and 7.3: a pill like the Card Tag chip; Mantine's pill is an
    // opaque gray.1 / dark.7.
    Pill: {
      defaultProps: { radius: 'xl' },
      styles: {
        root: { backgroundColor: 'var(--mj-chip-bg)', color: 'var(--mantine-color-text)' },
      },
    },
    // The `mj-option` rows of the theme Select (brief 3.1).
    TagsInput: {
      classNames: { option: 'mj-option' },
    },
    // As the theme Select: the frames draw a Lucide chevron-down (042).
    MultiSelect: {
      defaultProps: { rightSection: createElement(ChevronDown, { size: 16 }) },
      classNames: { option: 'mj-option' },
    },
    // 042: the frames (52, 80) draw a plain white thumb, no indicator dot.
    Switch: {
      defaultProps: { withThumbIndicator: false },
    },
    // Brief §3.2: the Progress track is translucent too (frames 50, 53); the
    // unchecked Switch track is a rule in global.css.
    Progress: {
      styles: { root: { backgroundColor: 'var(--mj-progress-track)' } },
    },
    EmptyState: {
      vars: () => ({ root: { '--empty-state-indicator-size': rem(24) } }),
    },
    ActionIcon: {
      defaultProps: { variant: 'subtle' },
      vars: (_theme: MantineTheme, props: ActionIconProps) =>
        props.variant === 'subtle' && props.color === undefined
          ? {
              root: {
                '--ai-color': 'var(--mantine-color-dimmed)',
                '--ai-hover': 'var(--mj-hover)',
                '--ai-hover-color': 'var(--mantine-color-text)',
              },
            }
          : { root: {} },
    },
    RichTextEditor: {
      classNames: { control: 'mj-rte-control' },
      styles: {
        control: { minWidth: rem(26), height: rem(26), '--control-icon-size': rem(16) },
        toolbar: { columnGap: rem(8) },
      },
    },
    // Brief §6.2: the Drawer is the floating glass panel of the desktop sidebar
    // (frame 94) over the `--mj-overlay` dim.
    Drawer: {
      defaultProps: { offset: 8, radius: 'xl' },
      classNames: { content: 'mj-glass' },
      styles: {
        content: SIDEBAR_GLASS,
        overlay: { '--overlay-bg': 'var(--mj-overlay)' },
      },
    },
  },
});

/**
 * motionTheme adds the transitions of brief §16 (041) to the theme: full, or
 * the 120 ms crossfades under `prefers-reduced-motion` (main.tsx picks one).
 * Every Modal (the Task modal too), the Drawer, every Menu, Popover and Tooltip
 * reads them from here.
 */
function motionTheme(reduced: boolean): MantineThemeOverride {
  const transitions = overlayTransitions(reduced);
  const overlayProps = { transitionProps: transitions.overlay };

  return mergeThemeOverrides(
    baseTheme,
    createTheme({
      components: {
        Modal: { defaultProps: { transitionProps: transitions.modal, overlayProps } },
        Drawer: { defaultProps: { transitionProps: transitions.drawer, overlayProps } },
        Menu: { defaultProps: { transitionProps: transitions.pop } },
        Popover: { defaultProps: { transitionProps: transitions.pop } },
        Tooltip: { defaultProps: { transitionProps: transitions.tooltip } },
      },
    }),
  );
}

export const theme = motionTheme(false);

export const reducedMotionTheme = motionTheme(true);

type Scheme = 'light' | 'dark';

/** Wallpaper mesh points 1…9, left to right, top to bottom (brief §2, §3.2). */
const wallpaper: Record<Scheme, string[]> = {
  light: [
    '#E8EEF8',
    '#EFEAF6',
    '#F6ECF0',
    '#E3EAF6',
    '#ECE9F5',
    '#F6EBE8',
    '#E4EFF3',
    '#EAE8F6',
    '#F6F0E6',
  ],
  dark: [
    '#15171E',
    '#1A1720',
    '#1D161C',
    '#161A24',
    '#1A1924',
    '#1F181D',
    '#151B20',
    '#191722',
    '#1C1719',
  ],
};

/** Project color dots, Apple system colors (brief §3.2). */
const projectDots: Record<Scheme, Record<ProjectColor, string>> = {
  light: {
    blue: '#007AFF',
    cyan: '#32ADE6',
    teal: '#30B0C7',
    green: '#34C759',
    yellow: '#FFCC00',
    orange: '#FF9500',
    red: '#FF3B30',
    grape: '#AF52DE',
  },
  dark: {
    blue: '#0A84FF',
    cyan: '#64D2FF',
    teal: '#40CBE0',
    green: '#30D158',
    yellow: '#FFD60A',
    orange: '#FF9F0A',
    red: '#FF453A',
    grape: '#BF5AF2',
  },
};

/** Brief §3.2: the Mantine variables whose defaults differ from the design, and the glass `--mj-*` colors. */
const appVariables: Record<Scheme, Record<string, string>> = {
  light: {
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
    // 042: placeholders are dimmed in the frames (60, 61, 80), not gray.5.
    '--mantine-color-placeholder': 'var(--mantine-color-dimmed)',
    // 040: default Buttons and disabled controls share the input glass (brief §3.2).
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
  },
  dark: {
    '--mantine-color-body': '#1C1C1EB3',
    '--mantine-color-text': '#F5F5F7',
    '--mantine-color-dimmed': '#98989D',
    '--mantine-color-bright': '#FFFFFF',
    '--mantine-color-anchor': '#409CFF',
    '--mantine-color-error': '#FF453A',
    // Mantine's next shade after blue.5 is blue.6, the light primary (brief §3.1).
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
  },
};

function schemeVariables(scheme: Scheme): Record<string, string> {
  const variables = { ...appVariables[scheme] };
  wallpaper[scheme].forEach((value, index) => {
    variables[`--mj-wall-${index + 1}`] = value;
  });
  for (const [color, value] of Object.entries(projectDots[scheme])) {
    variables[`--mj-dot-${color}`] = value;
  }

  return variables;
}

/** Brief 3.2 (phase E): the `/stats` series colors, in this order; then `other` and `none` (untagged). */
const chartVariables: Record<Scheme, Record<string, string>> = {
  light: {
    '--mj-chart-1': '#2A78D6',
    '--mj-chart-2': '#EB6834',
    '--mj-chart-3': '#1BAF7A',
    '--mj-chart-4': '#EDA100',
    '--mj-chart-5': '#E87BA4',
    '--mj-chart-6': '#6250D6',
    '--mj-chart-other': '#8E8E93',
    '--mj-chart-none': '#AEAEB2',
  },
  dark: {
    '--mj-chart-1': '#3987E5',
    '--mj-chart-2': '#D95926',
    '--mj-chart-3': '#199E70',
    '--mj-chart-4': '#C98500',
    '--mj-chart-5': '#D55181',
    '--mj-chart-6': '#9085E9',
    '--mj-chart-other': '#8E8E93',
    '--mj-chart-none': '#636366',
  },
};

export const cssVariablesResolver: CSSVariablesResolver = () => ({
  variables: motionVariables,
  light: { ...schemeVariables('light'), ...chartVariables.light },
  dark: { ...schemeVariables('dark'), ...chartVariables.dark },
});
