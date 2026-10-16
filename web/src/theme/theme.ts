import {
  type ActionIconProps,
  type CSSVariablesResolver,
  createTheme,
  type MantineTheme,
  rem,
} from '@mantine/core';

const fontFamily = "'Inter Variable', -apple-system, 'Segoe UI', Roboto, sans-serif";

/** The `other` keys the app frame reads. */
export interface AppFrameSizes {
  headerHeight: number;
  sidebarWidth: number;
  drawerWidth: number;
}

declare module '@mantine/core' {
  interface MantineThemeOther extends AppFrameSizes {}
}

export const theme = createTheme({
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
    xs: rem(2),
    sm: rem(4),
    md: rem(6),
    lg: rem(8),
    xl: rem(12),
  },
  defaultRadius: 'md',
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
  primaryColor: 'blue',
  primaryShade: { light: 6, dark: 5 },
  black: '#212529',
  white: '#ffffff',
  other: {
    sidebarWidth: 240,
    headerHeight: 48,
    drawerWidth: 280,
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
    InputWrapper: {
      vars: () => ({
        label: {},
        description: { '--input-description-size': 'var(--mantine-font-size-xs)' },
        error: { '--input-error-size': 'var(--mantine-font-size-xs)' },
        success: {},
      }),
    },
    NavLink: {
      classNames: { root: 'mj-nav', section: 'mj-nav-section' },
      styles: {
        root: { padding: '6px 8px', borderRadius: 'var(--mantine-radius-md)' },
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
    Modal: {
      styles: {
        title: { fontSize: rem(16), lineHeight: '24px', fontWeight: 600 },
      },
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
  },
});

const appVariables = {
  light: {
    '--mj-sidebar-bg': '#f8f9fa',
    '--mj-column-bg': '#f8f9fa',
    '--mj-card-bg': '#ffffff',
    '--mj-border': '#dee2e6',
    '--mj-border-hover': '#ced4da',
    '--mj-hover': '#f1f3f5',
    '--mj-card-hover': '#f1f3f5',
    '--mj-active': '#e9ecef',
    '--mj-row-hover': '#f8f9fa',
    '--mj-overdue': '#fa5252',
    '--mj-overdue-bg': '#fff5f5',
    '--mj-due-today': '#fd7e14',
    '--mj-due-today-bg': '#fff4e6',
    '--mj-chip-bg': '#f1f3f5',
    '--mj-final': '#40c057',
    '--mj-completed-opacity': '0.6',
  },
  dark: {
    '--mj-sidebar-bg': '#1f1f1f',
    '--mj-column-bg': '#1f1f1f',
    '--mj-card-bg': '#2e2e2e',
    '--mj-border': '#424242',
    '--mj-border-hover': '#696969',
    '--mj-hover': '#2e2e2e',
    '--mj-card-hover': '#3b3b3b',
    '--mj-active': '#3b3b3b',
    '--mj-row-hover': '#2e2e2e',
    '--mj-overdue': '#ff6b6b',
    '--mj-overdue-bg': 'rgba(255, 107, 107, 0.15)',
    '--mj-due-today': '#ff922b',
    '--mj-due-today-bg': 'rgba(255, 146, 43, 0.15)',
    '--mj-chip-bg': '#3b3b3b',
    '--mj-final': '#40c057',
    '--mj-completed-opacity': '0.6',
  },
};

export const cssVariablesResolver: CSSVariablesResolver = () => ({
  variables: {},
  light: { ...appVariables.light },
  dark: { ...appVariables.dark },
});
