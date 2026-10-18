import { Button, EmptyState } from '@mantine/core';
import { RefreshCw, TriangleAlert } from 'lucide-react';
import { Component, type ErrorInfo, type ReactNode, useEffect } from 'react';
import { useRouteError } from 'react-router';
import { t } from '../i18n/t';
import { reloadPage } from '../lib/reload';

/**
 * ErrorFallback is the crash screen of brief §12.2 and D4, placed like the
 * not-found page (brief §10.6: one third of the height): `app.crashed` with
 * `common.reload`. It carries no details: the log keeps the error.
 */
export function ErrorFallback() {
  return (
    <EmptyState pt="30vh" icon={<TriangleAlert size={24} />} title={t('app.crashed')}>
      <EmptyState.Actions>
        <Button
          variant="default"
          leftSection={<RefreshCw size={16} />}
          onClick={() => reloadPage()}
        >
          {t('common.reload')}
        </Button>
      </EmptyState.Actions>
    </EmptyState>
  );
}

/**
 * RouteErrorBoundary is the React Router `ErrorBoundary` of every route: a page
 * that throws renders the fallback while the layout around it stays.
 */
export function RouteErrorBoundary() {
  const error = useRouteError();

  useEffect(() => {
    console.error('[microjira] route error', error);
  }, [error]);

  return <ErrorFallback />;
}

export interface AppErrorBoundaryProps {
  children: ReactNode;
}

interface AppErrorBoundaryState {
  failed: boolean;
}

/**
 * AppErrorBoundary is the last line of defence outside the router: a render
 * error anywhere below it shows the same fallback instead of a blank page.
 */
export class AppErrorBoundary extends Component<AppErrorBoundaryProps, AppErrorBoundaryState> {
  state: AppErrorBoundaryState = { failed: false };

  static getDerivedStateFromError(): AppErrorBoundaryState {
    return { failed: true };
  }

  componentDidCatch(error: Error, info: ErrorInfo): void {
    console.error('[microjira] app error', error, info.componentStack);
  }

  render(): ReactNode {
    return this.state.failed ? <ErrorFallback /> : this.props.children;
  }
}
