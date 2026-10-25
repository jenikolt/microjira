import { MantineProvider } from '@mantine/core';
import { DatesProvider } from '@mantine/dates';
import { ModalsProvider } from '@mantine/modals';
import { Notifications } from '@mantine/notifications';
import { type QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { type ComponentType, type ReactNode, StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { setUnauthorizedHandler } from '../../../src/api/fetcher';
import { createQueryClient } from '../../../src/api/queryClient';
import { AppErrorBoundary } from '../../../src/components/ErrorFallback';
import { redirectToLogin } from '../../../src/features/auth/session';
import { installSubmitShortcut } from '../../../src/lib/submitShortcut';
import { routes } from '../../../src/router';
import { useReducedMotion } from '../../../src/theme/motion';
import { cssVariablesResolver, reducedMotionTheme, theme } from '../../../src/theme/theme';
import { memoryColorSchemeManager } from '../fixtures/scheme.ts';
import type { PlayStep } from '../frames/types.ts';
import { runPlaySteps } from './play.ts';
import 'dayjs/locale/ru';
import '@mantine/core/styles.css';
import '@mantine/tiptap/styles.css';
import '@mantine/dates/styles.css';
import '@mantine/notifications/styles.css';
import '../../../src/theme/global.css';

const colorSchemeManager = memoryColorSchemeManager();

/** The theme provider of `web/src/main.tsx`, with the theme control value kept in memory. */
function ThemeProvider({ children }: { children: ReactNode }) {
  const reduced = useReducedMotion();

  return (
    <MantineProvider
      theme={reduced ? reducedMotionTheme : theme}
      cssVariablesResolver={cssVariablesResolver}
      defaultColorScheme="auto"
      colorSchemeManager={colorSchemeManager}
    >
      {children}
    </MantineProvider>
  );
}

function sleep(ms: number): Promise<void> {
  return new Promise((resolve) => {
    window.setTimeout(resolve, ms);
  });
}

/**
 * waitForIdle waits until no query and no mutation has run for 300 ms, or
 * until the time limit: a frame with a request that never ends (a loading
 * state) is still ready then.
 */
async function waitForIdle(queryClient: QueryClient, limitMs = 4000): Promise<void> {
  const start = performance.now();
  let quiet = 0;

  while (performance.now() - start < limitMs && quiet < 3) {
    await sleep(100);
    quiet = queryClient.isFetching() === 0 && queryClient.isMutating() === 0 ? quiet + 1 : 0;
  }
}

/**
 * markReady sets `data-frame-ready` on `<html>` once the frame shows its state:
 * the data has arrived, the fonts are loaded, the after-render change of the
 * frame (frame 91: the network goes off) has run, the play steps have run and
 * the transitions after them have settled. `mockups:shots` waits for it.
 */
async function markReady(
  queryClient: QueryClient,
  steps: PlayStep[],
  afterRender: (() => void) | undefined,
): Promise<void> {
  await waitForIdle(queryClient);
  await document.fonts.ready;
  afterRender?.();

  if (steps.length > 0) {
    await runPlaySteps(steps);
    await waitForIdle(queryClient);
  }

  await sleep(400);
  document.documentElement.dataset.frameReady = 'true';
}

export interface RenderFrameOptions {
  /** The route of the frame with its names resolved to ids. */
  url: string;
  /** The play steps the page runs itself; empty under `mockups:shots`. */
  steps: PlayStep[];
  /** Runs once after the first render has settled, before the play steps. */
  afterRender?: () => void;
  /** The element of a design-only sheet; it replaces the product routes. */
  element?: ComponentType;
}

/**
 * renderFrame renders the product routes of `web/src/router.tsx` (or the
 * element of a design-only sheet) in a memory router at the frame route,
 * inside the providers of `web/src/main.tsx` with a fresh QueryClient.
 */
export function renderFrame({ url, steps, afterRender, element: Sheet }: RenderFrameOptions): void {
  const container = document.getElementById('root');

  if (container === null) {
    throw new Error('#root is missing in frame.html');
  }

  const router = createMemoryRouter(
    Sheet === undefined ? routes : [{ path: '*', element: <Sheet /> }],
    { initialEntries: [url] },
  );
  const queryClient = createQueryClient();

  setUnauthorizedHandler(() => redirectToLogin(router));
  installSubmitShortcut(window);

  createRoot(container).render(
    <StrictMode>
      <ThemeProvider>
        <DatesProvider settings={{ locale: 'ru', firstDayOfWeek: 1 }}>
          {/* A frame is a still state: a notification it shows stays (frame 48). */}
          <Notifications autoClose={false} />
          <ModalsProvider>
            <QueryClientProvider client={queryClient}>
              <AppErrorBoundary>
                <RouterProvider router={router} />
              </AppErrorBoundary>
            </QueryClientProvider>
          </ModalsProvider>
        </DatesProvider>
      </ThemeProvider>
    </StrictMode>,
  );

  void markReady(queryClient, steps, afterRender);
}
