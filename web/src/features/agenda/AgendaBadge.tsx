import { Badge } from '@mantine/core';
import { useGetAgenda } from '../../api/gen/endpoints/agenda/agenda';

/** The Agenda follows the clock while it stays open (task 023 decision). */
const REFETCH_INTERVAL = 60_000;

/**
 * AgendaBadge is the right section of the sidebar agenda item (P-8, brief 6.1):
 * the total Overdue count as a red filled Badge, round below 10 and a pill from
 * 10 up — the look of the 010 Project badges. At 0, while loading and after an
 * error it renders nothing. The page reads the same `getAgenda` cache entry, so
 * TanStack Query runs one refetch per interval for both observers.
 */
export function AgendaBadge() {
  const agenda = useGetAgenda({ query: { refetchInterval: REFETCH_INTERVAL } });
  const total = agenda.data?.overdueTotal ?? 0;

  if (total <= 0) {
    return null;
  }

  return (
    <Badge size="sm" variant="filled" color="red" circle={total < 10}>
      {total}
    </Badge>
  );
}
