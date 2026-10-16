import { Select, TextInput } from '@mantine/core';
import { notifications } from '@mantine/notifications';
import { useEffect, useMemo, useRef, useState } from 'react';
import { errorMessage, fieldErrorMessage } from '../../api/errors';
import { ApiError } from '../../api/fetcher';
import type { Settings } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { useSaveSettings } from './useSaveSettings';

/** The widest control of brief §10.5. */
const controlMaxWidth = 400;

/**
 * timeZoneOptions is the data of the time zone Select (P-18): every IANA name
 * this browser knows, sorted, plus the stored one, which
 * `Intl.supportedValuesOf` may leave out.
 */
function timeZoneOptions(current: string | null): string[] {
  const names =
    typeof Intl.supportedValuesOf === 'function' ? Intl.supportedValuesOf('timeZone') : [];
  const unique = new Set(names);

  if (current !== null) {
    unique.add(current);
  }

  return [...unique].sort();
}

/**
 * GeneralSection is the general section of brief §10.5: the Owner time zone
 * and the public URL, each saved on its own (P-7, P-18).
 */
export function GeneralSection({ settings }: { settings: Settings }) {
  const { save } = useSaveSettings();
  const [address, setAddress] = useState(settings.publicUrl ?? '');
  const [addressError, setAddressError] = useState<string | null>(null);
  const editing = useRef(false);

  const options = useMemo(() => timeZoneOptions(settings.timeZone), [settings.timeZone]);

  // A refetch of the settings must not overwrite what the Owner is typing.
  useEffect(() => {
    if (!editing.current) {
      setAddress(settings.publicUrl ?? '');
    }
  }, [settings.publicUrl]);

  const changeTimeZone = (value: string | null) => {
    if (value === null || value === settings.timeZone) {
      return;
    }

    // A failed save leaves the Select on the stored zone: the cache did not
    // change, so nothing re-renders it.
    save({ timeZone: value }).catch((failure: unknown) => {
      notifications.show({ color: 'red', message: errorMessage(failure) });
    });
  };

  /** saveAddress trims the field and sends it, or restores the stored value. */
  const saveAddress = () => {
    const trimmed = address.trim();
    const stored = settings.publicUrl ?? '';

    setAddressError(null);

    if (trimmed === stored) {
      setAddress(stored);

      return;
    }

    if (trimmed === '') {
      // The UI never clears the address: the next login would fill it in again.
      setAddress(stored);

      return;
    }

    save({ publicUrl: trimmed })
      .then((updated) => setAddress(updated.publicUrl ?? ''))
      .catch((failure: unknown) => {
        if (failure instanceof ApiError && failure.fieldErrors.publicUrl !== undefined) {
          setAddressError(fieldErrorMessage(failure.fieldErrors.publicUrl));

          return;
        }

        notifications.show({ color: 'red', message: errorMessage(failure) });
      });
  };

  return (
    <>
      <Select
        label={t('settings.timeZone')}
        data={options}
        value={settings.timeZone}
        onChange={changeTimeZone}
        searchable
        allowDeselect={false}
        maw={controlMaxWidth}
      />
      <TextInput
        label={t('settings.publicUrl')}
        description={t('settings.publicUrlHelp')}
        // Mantine 9 puts the description above the input; brief §10.5 draws it below.
        inputWrapperOrder={['label', 'input', 'description', 'error']}
        value={address}
        error={addressError}
        maw={controlMaxWidth}
        onFocus={() => {
          editing.current = true;
        }}
        onBlur={() => {
          editing.current = false;
          saveAddress();
        }}
        onChange={(event) => setAddress(event.currentTarget.value)}
        onKeyDown={(event) => {
          if (event.key === 'Enter') {
            saveAddress();
          }

          if (event.key === 'Escape') {
            setAddressError(null);
            setAddress(settings.publicUrl ?? '');
          }
        }}
      />
    </>
  );
}
