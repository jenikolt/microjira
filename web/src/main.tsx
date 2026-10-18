import { MantineProvider } from '@mantine/core';
import { DatesProvider } from '@mantine/dates';
import { ModalsProvider } from '@mantine/modals';
import { Notifications } from '@mantine/notifications';
import { QueryClientProvider } from '@tanstack/react-query';
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { RouterProvider } from 'react-router';
import { setUnauthorizedHandler } from './api/fetcher';
import { createQueryClient } from './api/queryClient';
import { AppErrorBoundary } from './components/ErrorFallback';
import { redirectToLogin } from './features/auth/session';
import { installSubmitShortcut } from './lib/submitShortcut';
import { router } from './router';
import { cssVariablesResolver, theme } from './theme/theme';
import 'dayjs/locale/ru';
import '@mantine/core/styles.css';
import '@mantine/tiptap/styles.css';
import '@mantine/dates/styles.css';
import '@mantine/notifications/styles.css';
import './theme/global.css';

const container = document.getElementById('root');

if (container === null) {
  throw new Error('#root is missing in index.html');
}

const queryClient = createQueryClient();

// An expired session anywhere in the app returns the Owner to the login page (P-17).
setUnauthorizedHandler(() => redirectToLogin(router));

// P-19: one `Ctrl+Enter` rule for every form and dialog of the app (brief §9.1).
installSubmitShortcut(window);

createRoot(container).render(
  <StrictMode>
    <MantineProvider
      theme={theme}
      cssVariablesResolver={cssVariablesResolver}
      defaultColorScheme="auto"
    >
      <DatesProvider settings={{ locale: 'ru', firstDayOfWeek: 1 }}>
        <Notifications />
        <ModalsProvider>
          <QueryClientProvider client={queryClient}>
            <AppErrorBoundary>
              <RouterProvider router={router} />
            </AppErrorBoundary>
          </QueryClientProvider>
        </ModalsProvider>
      </DatesProvider>
    </MantineProvider>
  </StrictMode>,
);
