import { useMediaQuery } from '@mantine/hooks';

/** The one mobile boundary of the app (P-19, brief §2): below Mantine's `sm`. */
export const MOBILE_QUERY = '(max-width: 47.99em)';

/** A device whose main pointer cannot hover: a touch layout (brief 7.3, 9.3). */
export const TOUCH_QUERY = '(hover: none)';

/**
 * useIsMobile answers whether the layout is the mobile one (P-19, brief 6.2):
 * below 48em the sidebar becomes a Drawer, the Board shows one Column at a
 * time, the header is compact and the Task modal is full screen.
 *
 * The value is read from `matchMedia` during the first render: with Mantine's
 * default it would be `false` first and correct itself in an effect, which on a
 * phone flashes the desktop layout. 003's test helper matches no query at all,
 * so the desktop tests of 012/014/020 keep the desktop layout.
 */
export function useIsMobile(): boolean {
  return useMediaQuery(MOBILE_QUERY, undefined, { getInitialValueInEffect: false }) === true;
}

/**
 * useIsTouchLayout answers whether the Card ⋯ menu must list the Columns inline
 * (brief 9.3): `Menu.Sub` opens only on hover or ArrowRight, which a touch
 * screen cannot do. True below 48em and on any device without a hovering
 * pointer, for example a tablet in landscape.
 */
export function useIsTouchLayout(): boolean {
  const touch = useMediaQuery(TOUCH_QUERY, undefined, { getInitialValueInEffect: false });

  return useIsMobile() || touch === true;
}
