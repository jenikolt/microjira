import type { CSSVariablesResolver } from '@mantine/core';
import { cssVariablesResolver as productCssVariablesResolver } from '@product/theme/theme';

/*
 * The planned theme (ADR 0008): the product theme of `web/src` plus (phase E,
 * task 049) the chart variables of brief 3.2 for `/stats`.
 */

export * from '@product/theme/theme';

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
