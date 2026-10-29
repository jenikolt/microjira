import { type CSSProperties, useEffect } from 'react';
import {
  frameName,
  frames,
  frameUrl,
  type VariantSpec,
  variantFromSlug,
  variantSpec,
} from '../frames/registry.ts';
import { viewHash } from './Gallery.tsx';
import { requestThumbs } from './thumbs.ts';

/** Every frame variant in gallery order: row by row, column by column. */
const sequence: { id: string; spec: VariantSpec }[] = frames.flatMap((frame) =>
  frame.variants.map((key) => ({ id: frame.id, spec: variantSpec(key) })),
);

const styles = {
  bar: {
    display: 'flex',
    gap: 16,
    alignItems: 'center',
    padding: '10px 16px',
    fontSize: 13,
    borderBottom: '1px solid #0000001a',
    background: '#e9e9ee',
  },
  name: { fontWeight: 600, flex: 1, textAlign: 'center' },
  stage: { padding: 16, overflow: 'auto' },
  frame: {
    display: 'block',
    margin: '0 auto',
    border: 0,
    boxShadow: '0 2px 12px #00000040',
    background: '#fff',
  },
} satisfies Record<string, CSSProperties>;

/**
 * Viewer shows one live frame in an iframe of its variant size, with links to
 * the previous and the next frame variant (also on ← and →). Opening it asks
 * the dev server for a new thumbnail of its variant.
 */
export function Viewer({ id, slug }: { id: string; slug: string }) {
  const index = sequence.findIndex((item) => item.id === id && item.spec.slug === slug);
  const spec = variantFromSlug(slug);
  const previous = index > 0 ? sequence[index - 1] : undefined;
  const next = index >= 0 && index < sequence.length - 1 ? sequence[index + 1] : undefined;

  // The viewer is where a frame is checked: its thumbnail follows (task 079).
  useEffect(() => {
    if (index >= 0 && spec !== undefined) {
      void requestThumbs([frameName(id, spec.key)], true);
    }
  }, [id, index, spec]);

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      const target =
        event.key === 'ArrowLeft' ? previous : event.key === 'ArrowRight' ? next : null;
      if (target !== null && target !== undefined) {
        window.location.hash = viewHash(target.id, target.spec);
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [previous, next]);

  if (index < 0 || spec === undefined) {
    return (
      <div style={styles.bar}>
        <a href="#/">← Gallery</a>
        <span>Unknown frame {id}</span>
      </div>
    );
  }

  return (
    <div>
      <div style={styles.bar}>
        <a href="#/">← Gallery</a>
        {previous === undefined ? (
          <span>‹ previous</span>
        ) : (
          <a href={viewHash(previous.id, previous.spec)}>
            ‹ {frameName(previous.id, previous.spec.key)}
          </a>
        )}
        <span style={styles.name}>
          {frameName(id, spec.key)} · {spec.width}×{spec.height}
        </span>
        {next === undefined ? (
          <span>next ›</span>
        ) : (
          <a href={viewHash(next.id, next.spec)}>{frameName(next.id, next.spec.key)} ›</a>
        )}
        <a href={frameUrl(id, spec.key)} target="_blank" rel="noreferrer">
          open alone
        </a>
      </div>
      <div style={styles.stage}>
        <iframe
          key={`${id}/${slug}`}
          title={frameName(id, spec.key)}
          src={frameUrl(id, spec.key)}
          width={spec.width}
          height={spec.height}
          style={styles.frame}
        />
      </div>
    </div>
  );
}
