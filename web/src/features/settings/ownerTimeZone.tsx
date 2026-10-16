import { createContext, type ReactNode, useContext, useEffect, useRef } from 'react';
import { useGetSettings } from '../../api/gen/endpoints/settings/settings';
import type { SettingsPatch } from '../../api/gen/model';
import { useSaveSettings } from './useSaveSettings';

/** The zone of the browser, which P-7 takes as the Owner time zone on the first login. */
export function browserTimeZone(): string {
  return Intl.DateTimeFormat().resolvedOptions().timeZone;
}

/** Every screen outside the provider reads UTC, which is what A-9 uses until the zone is set. */
const OwnerTimeZoneContext = createContext('UTC');

/**
 * OwnerTimeZoneProvider publishes the Owner time zone to every screen inside the
 * session guard (P-7): the stored zone, or UTC while the settings are on their
 * way or unreadable. On the first login it also stores the browser zone and the
 * address of the app once per page load (P-18).
 */
export function OwnerTimeZoneProvider({ children }: { children: ReactNode }) {
  const { data, error } = useGetSettings();
  const { save } = useSaveSettings();
  const bootstrapped = useRef(false);

  useEffect(() => {
    if (bootstrapped.current || data === undefined) {
      return;
    }

    bootstrapped.current = true;

    const patch: SettingsPatch = {};
    if (data.timeZone === null) {
      patch.timeZone = browserTimeZone();
    }
    if (data.publicUrl === null) {
      patch.publicUrl = window.location.origin;
    }

    if (patch.timeZone === undefined && patch.publicUrl === undefined) {
      return;
    }

    // A failure is ignored: the next page load offers the same fields again.
    save(patch).catch(() => undefined);
  }, [data, save]);

  if (data === undefined && error === null) {
    return null;
  }

  return (
    <OwnerTimeZoneContext.Provider value={data?.timeZone ?? 'UTC'}>
      {children}
    </OwnerTimeZoneContext.Provider>
  );
}

/** useOwnerTimeZone is the zone every displayed date goes through (A-9, A-14.5). */
export function useOwnerTimeZone(): string {
  return useContext(OwnerTimeZoneContext);
}
