import { EmptyState } from '@mantine/core';
import { FileQuestionMark } from 'lucide-react';
import { t } from '../i18n/t';

/** Brief §10.6: the sidebar is the way out, so there is no button. */
export function NotFoundPage() {
  return <EmptyState pt="30vh" icon={<FileQuestionMark size={24} />} title={t('notFound.title')} />;
}
