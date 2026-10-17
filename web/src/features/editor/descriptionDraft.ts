/**
 * DescriptionDraft is the unsaved Description of one Task: the text plus the
 * Task version it was edited against. It survives a reload of the page and a
 * redirect to the login page (P-17).
 */
export interface DescriptionDraft {
  markdown: string;
  baseVersion: number;
}

const KEY_PREFIX = 'mj.descriptionDraft.';

function draftKey(taskId: number): string {
  return `${KEY_PREFIX}${taskId}`;
}

/**
 * readDraft returns the stored draft of `taskId`, or `null` when there is none,
 * the stored JSON is broken, or `sessionStorage` is not available.
 */
export function readDraft(taskId: number): DescriptionDraft | null {
  try {
    const raw = sessionStorage.getItem(draftKey(taskId));
    if (raw === null) {
      return null;
    }

    const parsed: unknown = JSON.parse(raw);
    if (typeof parsed !== 'object' || parsed === null) {
      return null;
    }

    const { markdown, baseVersion } = parsed as Partial<DescriptionDraft>;
    if (typeof markdown !== 'string' || typeof baseVersion !== 'number') {
      return null;
    }

    return { markdown, baseVersion };
  } catch {
    return null;
  }
}

/**
 * writeDraft stores the draft of `taskId`. A private window and a full quota both
 * throw: the draft is a convenience, so the error is ignored and the save goes on.
 */
export function writeDraft(taskId: number, draft: DescriptionDraft): void {
  try {
    sessionStorage.setItem(draftKey(taskId), JSON.stringify(draft));
  } catch {
    // No sessionStorage, or no room in it (P-17): the Description still saves.
  }
}

/** clearDraft forgets the draft of `taskId`; a storage error is ignored like a write. */
export function clearDraft(taskId: number): void {
  try {
    sessionStorage.removeItem(draftKey(taskId));
  } catch {
    // Same as writeDraft: the draft is not the data.
  }
}
