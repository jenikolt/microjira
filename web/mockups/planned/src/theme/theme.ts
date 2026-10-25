import { type CSSVariablesResolver, createTheme, mergeThemeOverrides } from '@mantine/core';
import {
  cssVariablesResolver as productCssVariablesResolver,
  reducedMotionTheme as productReducedMotionTheme,
  theme as productTheme,
} from '@product/theme/theme';
import { ChevronDown } from 'lucide-react';
import { createElement } from 'react';

/*
 * The planned theme (ADR 0008): the product theme of `web/src` plus the phase
 * B overrides of brief 3.1 (task 046): `SegmentedControl` and `Pill`, so the
 * stock «Важность» control and the Tag pills sit on the glass, and the
 * `mj-option` rows of the theme Select for `TagsInput` and `MultiSelect`;
 * (phase E, task 049) the chart variables of brief 3.2 for `/stats`.
 */

export * from '@product/theme/theme';

const phaseB = createTheme({
  components: {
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
    TagsInput: {
      classNames: { option: 'mj-option' },
    },
    // As the theme Select: the frames draw a Lucide chevron-down (042).
    MultiSelect: {
      defaultProps: { rightSection: createElement(ChevronDown, { size: 16 }) },
      classNames: { option: 'mj-option' },
    },
  },
});

export const theme = mergeThemeOverrides(productTheme, phaseB);

export const reducedMotionTheme = mergeThemeOverrides(productReducedMotionTheme, phaseB);

/** Brief 3.2 (phase E): the `/stats` series colors, in this order; then «Другое» and «Без тегов». */
const chartVariables = {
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

export const cssVariablesResolver: CSSVariablesResolver = (mantineTheme) => {
  const product = productCssVariablesResolver(mantineTheme);
  return {
    variables: product.variables,
    light: { ...product.light, ...chartVariables.light },
    dark: { ...product.dark, ...chartVariables.dark },
  };
};
