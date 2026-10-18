import { Alert, Button, Flex, Text } from '@mantine/core';
import { useQueryClient } from '@tanstack/react-query';
import { Info, RefreshCw, TriangleAlert } from 'lucide-react';
import { useEffect, useRef } from 'react';
import { getMeta, useGetMeta } from '../api/gen/endpoints/meta/meta';
import { t } from '../i18n/t';
import { useNetworkState } from '../lib/network';
import { reloadPage } from '../lib/reload';

/** The banner row of brief §6.1 and frames 91/92: one row is 36 px. */
const BANNER_HEIGHT = 36;

/** P-19: the probe asks `getMeta` every 10 s while the server is unreachable. */
const PROBE_INTERVAL_MS = 10_000;

/** A-14.1: the version query refetches every 5 minutes and on window focus. */
const META_REFETCH_INTERVAL_MS = 300_000;

/**
 * The first `getMeta` answer of this page load, when the build carries no
 * version of its own (`go tool task dev`, a Docker image). It is a module
 * variable and not React state: the first answer is the build version, because
 * the SPA is embedded in the binary that answers (Contracts).
 */
let firstSeenVersion: string | null = null;

/** buildVersion is the `VITE_APP_VERSION` build stamp, trimmed; `null` when absent. */
export function buildVersion(): string | null {
  const raw = import.meta.env.VITE_APP_VERSION;

  if (typeof raw !== 'string') {
    return null;
  }

  const trimmed = raw.trim();

  return trimmed === '' ? null : trimmed;
}

/** isNewVersion is P-19's rule: a known build version that the server no longer is. */
export function isNewVersion(expected: string | null, server: string): boolean {
  return expected !== null && server !== '' && server !== expected;
}

/** resetVersionState clears the remembered first answer; the tests call it. */
export function resetVersionState(): void {
  firstSeenVersion = null;
}

/** The icon box of the banner: 16 px inside the stock 20 px slot, 8 px from the text. */
const ICON_STYLES = {
  icon: { width: 16, height: 16, marginInlineEnd: 8, marginTop: 0 },
  wrapper: { alignItems: 'center' },
  body: { flex: 1, minWidth: 0 },
};

/**
 * AppBanners is the two banners of P-19 and brief §6.1 under the header, above
 * the page: `app.offline` while the browser is offline or the server does not
 * answer, and `app.newVersion` when `getMeta` reports a version other than this
 * build's. It also owns the recovery probe and publishes the banner height to
 * CSS as `--mj-banner-height` (frames 91/92: 36 px per row).
 */
export function AppBanners() {
  const network = useNetworkState();
  const queryClient = useQueryClient();
  const meta = useGetMeta({ query: { refetchInterval: META_REFETCH_INTERVAL_MS } });
  const serverVersion = meta.data?.version ?? null;

  // The first answer of this page load is the build version, when the build
  // carries none (Contracts).
  if (firstSeenVersion === null && serverVersion !== null) {
    firstSeenVersion = serverVersion;
  }

  const expected = buildVersion() ?? firstSeenVersion;
  const offline = network.browserOffline || network.serverUnreachable;
  const newVersion = serverVersion !== null && isNewVersion(expected, serverVersion);
  const shownCount = Number(offline) + Number(newVersion);

  // P-19: while only the server is gone, one plain `getMeta` at once and then
  // every 10 s; the fetcher reports the outcome, so no answer handling here.
  useEffect(() => {
    if (!network.serverUnreachable || network.browserOffline) {
      return;
    }

    void getMeta().catch(() => undefined);

    const timer = window.setInterval(() => {
      void getMeta().catch(() => undefined);
    }, PROBE_INTERVAL_MS);

    return () => window.clearInterval(timer);
  }, [network.serverUnreachable, network.browserOffline]);

  // A recovered server refreshes every query that is on screen once (P-19).
  const wasUnreachable = useRef(network.serverUnreachable);

  useEffect(() => {
    if (wasUnreachable.current && !network.serverUnreachable) {
      void queryClient.invalidateQueries({ refetchType: 'active' });
    }

    wasUnreachable.current = network.serverUnreachable;
  }, [network.serverUnreachable, queryClient]);

  // brief 6.1: the banners push the page down; CSS reads their total height.
  useEffect(() => {
    document.documentElement.style.setProperty(
      '--mj-banner-height',
      `${BANNER_HEIGHT * shownCount}px`,
    );

    return () => {
      document.documentElement.style.setProperty('--mj-banner-height', '0px');
    };
  }, [shownCount]);

  return (
    <>
      {offline ? (
        <Alert
          variant="light"
          color="red"
          radius={0}
          mih={BANNER_HEIGHT}
          py={8}
          px={16}
          styles={ICON_STYLES}
          icon={<TriangleAlert size={16} style={{ color: 'var(--mj-overdue)' }} />}
        >
          <Text fz="sm" lh="sm" fw={500}>
            {t('app.offline')}
          </Text>
        </Alert>
      ) : null}
      {newVersion ? (
        <Alert
          variant="light"
          color="blue"
          radius={0}
          mih={BANNER_HEIGHT}
          // The 26 px button inside an 8 px padding would make the row 42 px.
          // Frames 91/92 fix one banner row at 36 px: 4 + 26 + 4 plus the 1 px
          // transparent Alert border = 36.
          py={4}
          px={16}
          styles={ICON_STYLES}
          icon={<Info size={16} style={{ color: 'var(--mantine-color-blue-6)' }} />}
        >
          <Flex align="center" gap={8} wrap="nowrap">
            <Text fz="sm" lh="sm" fw={500} style={{ flex: 1, minWidth: 0 }} truncate>
              {t('app.newVersion')}
            </Text>
            <Button
              size="compact-sm"
              leftSection={<RefreshCw size={16} />}
              onClick={() => reloadPage()}
            >
              {t('common.reload')}
            </Button>
          </Flex>
        </Alert>
      ) : null}
    </>
  );
}
