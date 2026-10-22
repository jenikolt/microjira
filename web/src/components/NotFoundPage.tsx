import { EmptyState } from '@mantine/core';
import { FileQuestionMark } from 'lucide-react';
import { t } from '../i18n/t';

/**
 * Brief §10.6: the sidebar is the way out, so there is no button. Frame 90 puts
 * the EmptyState where the Agenda puts its own (frame 12).
 */
export function NotFoundPage() {
  return (
    <EmptyState
      pt={{ base: 96, sm: 250 }}
      icon={<FileQuestionMark size={24} />}
      title={t('notFound.title')}
    />
  );
}
