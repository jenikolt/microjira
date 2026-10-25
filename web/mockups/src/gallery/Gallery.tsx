import { type CSSProperties, useEffect, useRef, useState } from 'react';
import { frameName, frames, frameUrl, type VariantSpec, variants } from '../frames/registry.ts';
import type { FrameDef } from '../frames/types.ts';

/** The hash of the frame viewer of one variant. */
export function viewHash(id: string, spec: VariantSpec): string {
  return `#/view/${encodeURIComponent(id)}/${spec.slug}`;
}

const zoomKey = 'mockups.gallery.zoom';
const filterKey = 'mockups.gallery.filter';

/** A per-viewer convenience: storage may be missing or blocked, so every access is guarded. */
function readStored(key: string, fallback: string): string {
  try {
    return window.localStorage.getItem(key) ?? fallback;
  } catch {
    return fallback;
  }
}

function writeStored(key: string, value: string): void {
  try {
    window.localStorage.setItem(key, value);
  } catch {
    // No storage: the value lives until the reload.
  }
}

/** A frame matches an ID prefix (`2`, `20-board`) or one of its phase letters (`C1`). */
export function matchesFilter(frame: FrameDef, filter: string): boolean {
  const value = filter.trim().toLowerCase();
  if (value === '') {
    return true;
  }
  return (
    frame.id.toLowerCase().startsWith(value) ||
    (frame.phases ?? []).some((phase) => phase.toLowerCase() === value)
  );
}

const cellGap = 16;

const styles = {
  page: { padding: 16 },
  toolbar: {
    position: 'sticky',
    top: 0,
    zIndex: 1,
    display: 'flex',
    flexWrap: 'wrap',
    gap: 16,
    alignItems: 'center',
    padding: '12px 16px',
    margin: '-16px -16px 16px',
    background: '#e9e9eeee',
    borderBottom: '1px solid #0000001a',
  },
  title: { fontSize: 16, fontWeight: 600, margin: 0 },
  label: { display: 'flex', gap: 8, alignItems: 'center', fontSize: 13 },
  input: { font: 'inherit', padding: '4px 8px', width: 220 },
  table: { borderCollapse: 'separate', borderSpacing: `${cellGap}px 0` },
  head: { fontSize: 12, fontWeight: 600, textAlign: 'left', paddingBottom: 8, color: '#6e6e73' },
  rowId: {
    fontSize: 13,
    fontWeight: 600,
    verticalAlign: 'top',
    paddingTop: 4,
    paddingBottom: 24,
    whiteSpace: 'nowrap',
  },
  cell: { verticalAlign: 'top', paddingBottom: 24 },
  caption: { fontSize: 12, marginTop: 6, color: '#3a3a3c', whiteSpace: 'nowrap' },
  empty: { fontSize: 12, color: '#aeaeb2' },
} satisfies Record<string, CSSProperties>;

interface FrameCellProps {
  frame: FrameDef;
  spec: VariantSpec;
  zoom: number;
}

/**
 * FrameCell is one scaled iframe of the frame page at its variant viewport. It
 * loads when it scrolls into view; a click opens the frame viewer.
 */
function FrameCell({ frame, spec, zoom }: FrameCellProps) {
  const ref = useRef<HTMLAnchorElement>(null);
  const [visible, setVisible] = useState(false);

  useEffect(() => {
    const element = ref.current;
    if (element === null || visible) {
      return;
    }
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) {
          setVisible(true);
        }
      },
      { rootMargin: '300px' },
    );
    observer.observe(element);
    return () => observer.disconnect();
  }, [visible]);

  const name = frameName(frame.id, spec.key);

  return (
    <a ref={ref} href={viewHash(frame.id, spec)} title={name} style={{ color: 'inherit' }}>
      <div
        style={{
          width: spec.width * zoom,
          height: spec.height * zoom,
          overflow: 'hidden',
          borderRadius: 6,
          background: '#ffffff80',
          boxShadow: '0 1px 4px #0000002e',
        }}
      >
        {visible ? (
          <iframe
            title={name}
            src={frameUrl(frame.id, spec.key)}
            width={spec.width}
            height={spec.height}
            tabIndex={-1}
            style={{
              border: 0,
              transform: `scale(${zoom})`,
              transformOrigin: '0 0',
              pointerEvents: 'none',
            }}
          />
        ) : null}
      </div>
      <div style={styles.caption}>{name}</div>
    </a>
  );
}

/**
 * Gallery shows every registered frame in brief §13 order: one row per ID, the
 * columns D light, D dark, M light, M dark, an empty cell where the frame has no
 * such variant.
 */
export function Gallery() {
  const [zoom, setZoom] = useState(() => Number(readStored(zoomKey, '0.2')) || 0.2);
  const [filter, setFilter] = useState(() => readStored(filterKey, ''));

  const shown = frames.filter((frame) => matchesFilter(frame, filter));

  return (
    <div style={styles.page}>
      <div style={styles.toolbar}>
        <h1 style={styles.title}>microjira mockups</h1>
        <label style={styles.label}>
          Filter
          <input
            style={styles.input}
            value={filter}
            placeholder="ID prefix or phase letter"
            onChange={(event) => {
              setFilter(event.target.value);
              writeStored(filterKey, event.target.value);
            }}
          />
        </label>
        <label style={styles.label}>
          Zoom
          <input
            type="range"
            min={0.1}
            max={0.6}
            step={0.05}
            value={zoom}
            onChange={(event) => {
              setZoom(Number(event.target.value));
              writeStored(zoomKey, event.target.value);
            }}
          />
          {Math.round(zoom * 100)}%
        </label>
        <span style={styles.label}>
          {shown.length} of {frames.length} frames
        </span>
      </div>
      <table style={styles.table}>
        <thead>
          <tr>
            <th style={styles.head}>ID</th>
            {variants.map((spec) => (
              <th key={spec.key} style={styles.head}>
                {spec.device} {spec.scheme}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {shown.map((frame) => (
            <tr key={frame.id}>
              <td style={styles.rowId}>{frame.id}</td>
              {variants.map((spec) => (
                <td key={spec.key} style={styles.cell}>
                  {frame.variants.includes(spec.key) ? (
                    <FrameCell frame={frame} spec={spec} zoom={zoom} />
                  ) : (
                    <div
                      style={{ ...styles.empty, width: spec.width * zoom }}
                      data-empty-variant={spec.key}
                    >
                      —
                    </div>
                  )}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
