import { useCallback, useEffect, useState } from 'react';
import type { QueueState, ThumbEntry, ThumbIndex } from '../../scripts/thumbnails.ts';

/**
 * The client of the thumbnail cache (task 079, `scripts/thumbnails.ts`): the
 * index, the refresh request and the HMR events of the dev server. The static
 * build has no cache: `available` is false there and nothing is requested, so
 * the gallery shows its placeholders.
 */

export type { QueueState, ThumbEntry, ThumbIndex };

/** The cache lives in the dev server only; the static build has no HMR client. */
export const thumbsAvailable = import.meta.hot !== undefined;

const idleQueue: QueueState = { pending: 0, done: 0, total: 0 };

/** The thumbnail URL of a frame name; `capturedAt` busts the browser cache after a capture. */
export function thumbUrl(name: string, capturedAt: string): string {
  return `./__thumbs/${encodeURIComponent(name)}.jpg?t=${encodeURIComponent(capturedAt)}`;
}

/** Asks the dev server for captures; `force: false` captures only the missing names. */
export async function requestThumbs(names: string[], force: boolean): Promise<QueueState | null> {
  if (!thumbsAvailable || names.length === 0) {
    return null;
  }
  try {
    const response = await fetch('./__thumbs/refresh', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ names, force }),
    });
    if (!response.ok) {
      console.warn('thumbnails: refresh refused', await response.text());
      return null;
    }
    const body = (await response.json()) as { queue: QueueState };
    return body.queue;
  } catch (error) {
    console.warn('thumbnails: refresh failed', error);
    return null;
  }
}

export interface Thumbs {
  /** False in the static build: no cache, no button. */
  available: boolean;
  /** False until the index has been read. */
  loaded: boolean;
  thumbs: ThumbIndex;
  queue: QueueState;
  /** Requests captures and shows the queue at once. */
  refresh: (names: string[], force: boolean) => void;
}

/**
 * useThumbs reads the index once, then follows the captures through the HMR
 * events `mockups:thumb` and `mockups:thumbs-queue`. `missing` gets the names
 * of `names` that have no file yet; they are requested on load.
 */
export function useThumbs(names: string[]): Thumbs {
  const [thumbs, setThumbs] = useState<ThumbIndex>({});
  const [queue, setQueue] = useState<QueueState>(idleQueue);
  const [loaded, setLoaded] = useState(false);
  const key = names.join('\n');

  const refresh = useCallback((requested: string[], force: boolean) => {
    void requestThumbs(requested, force).then((state) => {
      if (state !== null) {
        setQueue(state);
      }
    });
  }, []);

  useEffect(() => {
    const hot = import.meta.hot;
    if (hot === undefined) {
      return;
    }
    const onThumb = (data: ThumbEntry & { name: string }) => {
      const { name, ...entry } = data;
      setThumbs((current) => ({ ...current, [name]: entry }));
    };
    const onQueue = (state: QueueState) => setQueue(state);
    hot.on('mockups:thumb', onThumb);
    hot.on('mockups:thumbs-queue', onQueue);
    return () => {
      hot.off('mockups:thumb', onThumb);
      hot.off('mockups:thumbs-queue', onQueue);
    };
  }, []);

  useEffect(() => {
    if (!thumbsAvailable) {
      return;
    }
    let cancelled = false;
    void (async () => {
      try {
        const response = await fetch('./__thumbs/index.json');
        if (!response.ok || cancelled) {
          return;
        }
        const body = (await response.json()) as { thumbs: ThumbIndex; queue: QueueState };
        setThumbs(body.thumbs);
        setQueue(body.queue);
        setLoaded(true);
        const missing = key
          .split('\n')
          .filter((name) => name !== '' && (body.thumbs[name]?.capturedAt ?? null) === null);
        refresh(missing, false);
      } catch (error) {
        console.warn('thumbnails: index failed', error);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [key, refresh]);

  return { available: thumbsAvailable, loaded, thumbs, queue, refresh };
}
