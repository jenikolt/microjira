import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { clearDraft, readDraft, writeDraft } from './descriptionDraft';

const TASK = 105;

beforeEach(() => {
  sessionStorage.clear();
});

afterEach(() => {
  vi.restoreAllMocks();
  sessionStorage.clear();
});

describe('descriptionDraft', () => {
  it('write read clear', () => {
    // AC-10: a written draft reads back with its base version.
    expect(readDraft(TASK)).toBeNull();
    writeDraft(TASK, { markdown: 'draft text', baseVersion: 4 });
    expect(readDraft(TASK)).toEqual({ markdown: 'draft text', baseVersion: 4 });
    // The key is per Task.
    expect(readDraft(106)).toBeNull();

    clearDraft(TASK);
    expect(readDraft(TASK)).toBeNull();
    // A cleared draft is not an error.
    clearDraft(TASK);
  });

  it('ignores bad json', () => {
    // AC-10: a value that is not a draft reads as no draft.
    sessionStorage.setItem('mj.descriptionDraft.105', '{not json');
    expect(readDraft(TASK)).toBeNull();
    sessionStorage.setItem('mj.descriptionDraft.105', '{"markdown":5}');
    expect(readDraft(TASK)).toBeNull();
    sessionStorage.setItem('mj.descriptionDraft.105', 'null');
    expect(readDraft(TASK)).toBeNull();
  });

  it('storage errors are ignored', () => {
    // AC-10: a throwing sessionStorage (private mode, quota) breaks neither call.
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
      throw new Error('SecurityError');
    });
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new Error('QuotaExceededError');
    });
    vi.spyOn(Storage.prototype, 'removeItem').mockImplementation(() => {
      throw new Error('SecurityError');
    });

    expect(() => writeDraft(TASK, { markdown: 'x', baseVersion: 1 })).not.toThrow();
    expect(readDraft(TASK)).toBeNull();
    expect(() => clearDraft(TASK)).not.toThrow();
  });
});
