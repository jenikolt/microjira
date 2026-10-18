import { mockMatchMedia } from './matchMedia';

/** The two viewports the app switches between (P-19, brief §2). */
export type ViewportKind = 'mobile' | 'desktop';

/**
 * mockViewport makes jsdom answer the viewport queries of the app the way a
 * browser of that width would (P-19): `mobile` matches the max-width and the
 * touch query of `lib/useIsMobile.ts`, `desktop` the min-width one of
 * `lib/useIsDesktop.ts`. Every narrower query — `(min-width: 30em)` and the
 * like — matches neither, and `mockMatchMedia` is the one place the window is
 * replaced, so `test/setup.ts` still resets it after each test.
 */
export function mockViewport(kind: ViewportKind): void {
  mockMatchMedia((query) =>
    kind === 'mobile'
      ? query.includes('max-width') || query.includes('hover: none')
      : query.includes('min-width'),
  );
}
