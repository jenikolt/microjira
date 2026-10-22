import { Modal, rem } from '@mantine/core';
import type { Attachment } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { useModalPresence } from '../../theme/motion';

/** The props of the full-size Attachment modal of brief 8.4. */
export interface AttachmentLightboxProps {
  attachment: Attachment;
  onClose: () => void;
}

/**
 * AttachmentLightbox shows one Attachment full size over the Task modal (P-11,
 * brief 8.4): a Mantine `Modal` of size `auto`, centered, titled with the file
 * name at 12/18, and the image fitting 90 vw × 80 vh with `object-fit: contain`
 * on the body background. A click on the thumbnail of the panel opens it.
 */
export function AttachmentLightbox({ attachment, onClose }: AttachmentLightboxProps) {
  // Brief §16 (041): the lightbox opens and closes on the Modal path.
  const presence = useModalPresence(onClose);

  return (
    <Modal
      opened={presence.opened}
      onClose={presence.close}
      onExitTransitionEnd={presence.onExitTransitionEnd}
      size="auto"
      centered
      title={attachment.fileName}
      closeButtonProps={{ 'aria-label': t('common.close') }}
      // The global Modal override of theme.ts makes a title 16/24 600; the
      // lightbox title is the file name at 12/18 (brief 8.4).
      styles={{ title: { fontSize: rem(12), lineHeight: '18px', fontWeight: 400 } }}
    >
      <img
        src={attachment.url}
        alt={attachment.fileName}
        style={{
          display: 'block',
          maxWidth: '90vw',
          maxHeight: '80vh',
          objectFit: 'contain',
          background: 'var(--mantine-color-body)',
          border: '1px solid var(--mj-border)',
        }}
      />
    </Modal>
  );
}
