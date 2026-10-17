import { useMediaQuery } from '@mantine/hooks';

/** The one desktop boundary of the Board (A-14.8, brief §2): 48em is Mantine's `sm`. */
export const DESKTOP_QUERY = '(min-width: 48em)';

/**
 * useIsDesktop answers whether the layout is the desktop one: below 48em the
 * Board shows one Column at a time and Cards move through their ⋯ menu only
 * (P-19, brief 7.6). Drag & drop of Cards and Columns is off there.
 */
export function useIsDesktop(): boolean {
  return useMediaQuery(DESKTOP_QUERY) === true;
}
