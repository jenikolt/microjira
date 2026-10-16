import { useQueryClient } from '@tanstack/react-query';
import { getGetAgendaQueryKey } from '../../api/gen/endpoints/agenda/agenda';
import {
  getGetSettingsQueryKey,
  useUpdateSettings,
} from '../../api/gen/endpoints/settings/settings';
import type { Settings, SettingsPatch } from '../../api/gen/model';

/**
 * useSaveSettings is the one writer of the Settings page (A-14.3): it patches
 * the settings, puts the answer into the settings cache, and refreshes the
 * Agenda, whose groups depend on the Owner time zone (P-7, P-8).
 */
export function useSaveSettings(): {
  save: (patch: SettingsPatch) => Promise<Settings>;
  pending: boolean;
} {
  const queryClient = useQueryClient();

  const mutation = useUpdateSettings({
    mutation: {
      onSuccess: (settings) => {
        queryClient.setQueryData(getGetSettingsQueryKey(), settings);
        void queryClient.invalidateQueries({ queryKey: getGetAgendaQueryKey() });
      },
    },
  });

  return {
    save: (patch) => mutation.mutateAsync({ data: patch }),
    pending: mutation.isPending,
  };
}
