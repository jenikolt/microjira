import { type CSSProperties, useState } from 'react';
import { frameName, frames, type VariantSpec, variants } from '../frames/registry.ts';
import type { FrameDef } from '../frames/types.ts';
import { type ThumbEntry, thumbUrl, useThumbs } from './thumbs.ts';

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
  thumb: {
    position: 'relative',
    overflow: 'hidden',
    borderRadius: 6,
    background: '#ffffff80',
    boxShadow: '0 1px 4px #0000002e',
  },
  image: { display: 'block', objectFit: 'cover', objectPosition: 'top' },
  placeholder: {
    display: 'flex',
    flexDirection: 'column',
    gap: 4,
    alignItems: 'center',
    justifyContent: 'center',
    height: '100%',
    padding: 8,
    boxSizing: 'border-box',
    fontSize: 11,
    color: '#6e6e73',
    textAlign: 'center',
  },
  badge: {
    position: 'absolute',
    top: 4,
    right: 4,
    minWidth: 18,
    height: 18,
    borderRadius: 9,
    background: '#d70015',
    color: '#ffffff',
    fontSize: 12,
    fontWeight: 700,
    lineHeight: '18px',
    textAlign: 'center',
    cursor: 'help',
  },
  button: { font: 'inherit', fontSize: 13, padding: '4px 10px' },
} satisfies Record<string, CSSProperties>;

interface ThumbnailCellProps {
  frame: FrameDef;
  spec: VariantSpec;
  zoom: number;
  entry: ThumbEntry | undefined;
  capturing: boolean;
}

const pad = (value: number) => String(value).padStart(2, '0');

/** `captured HH:MM`, with the date when the capture was not today. */
export function capturedLabel(capturedAt: string, now: Date = new Date()): string {
  const at = new Date(capturedAt);
  const time = `${pad(at.getHours())}:${pad(at.getMinutes())}`;
  const today =
    at.getFullYear() === now.getFullYear() &&
    at.getMonth() === now.getMonth() &&
    at.getDate() === now.getDate();
  return today
    ? `captured ${time}`
    : `captured ${at.getFullYear()}-${pad(at.getMonth() + 1)}-${pad(at.getDate())} ${time}`;
}

/**
 * ThumbnailCell is the captured JPEG of one frame variant (task 079), scaled
 * to the zoom; without a file, a placeholder with the frame name. A badge
 * lists the problems of the last capture. A click opens the frame viewer, the
 * only place where a frame runs live.
 */
function ThumbnailCell({ frame, spec, zoom, entry, capturing }: ThumbnailCellProps) {
  const name = frameName(frame.id, spec.key);
  const capturedAt = entry?.capturedAt ?? null;
  const problems = entry?.problems ?? [];
  const width = Math.round(spec.width * zoom);
  const height = Math.round(spec.height * zoom);

  return (
    <a
      href={viewHash(frame.id, spec)}
      title={capturedAt === null ? name : `${name} · ${capturedLabel(capturedAt)}`}
      style={{ color: 'inherit', display: 'block' }}
      data-frame-name={name}
    >
      <div style={{ ...styles.thumb, width, height }}>
        {capturedAt === null ? (
          <div style={styles.placeholder}>
            <span>{name}</span>
            {capturing ? <span>capturing…</span> : null}
          </div>
        ) : (
          <img
            src={thumbUrl(name, capturedAt)}
            alt={name}
            width={width}
            height={height}
            loading="lazy"
            decoding="async"
            style={styles.image}
          />
        )}
        {problems.length > 0 ? (
          <span style={styles.badge} title={problems.join('\n')} data-thumb-problems>
            !
          </span>
        ) : null}
      </div>
      <div style={styles.caption}>{name}</div>
    </a>
  );
}

/** The frame names of every variant of `list`, in gallery order. */
function variantNames(list: FrameDef[]): string[] {
  return list.flatMap((frame) => frame.variants.map((key) => frameName(frame.id, key)));
}

/** Every registered frame name: the gallery requests those without a thumbnail on load. */
const allNames = variantNames(frames);

/**
 * Gallery shows every registered frame in brief §13 order: one row per ID, the
 * columns D light, D dark, M light, M dark, an empty cell where the frame has no
 * such variant. Each cell is a captured thumbnail (task 079): «Refresh
 * thumbnails» recaptures the variants the filter shows.
 */
export function Gallery() {
  const [zoom, setZoom] = useState(() => Number(readStored(zoomKey, '0.2')) || 0.2);
  const [filter, setFilter] = useState(() => readStored(filterKey, ''));

  const shown = frames.filter((frame) => matchesFilter(frame, filter));
  const { available, thumbs, queue, refresh } = useThumbs(allNames);
  const running = queue.pending > 0;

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
        {available ? (
          <span style={styles.label}>
            <button
              type="button"
              style={styles.button}
              disabled={running}
              onClick={() => refresh(variantNames(shown), true)}
            >
              Refresh thumbnails
            </button>
            {running ? (
              <span data-thumbs-progress>
                {queue.done} / {queue.total}
              </span>
            ) : null}
          </span>
        ) : (
          <span style={styles.label}>
            Thumbnails need <code>go tool task mockups</code>
          </span>
        )}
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
                    <ThumbnailCell
                      frame={frame}
                      spec={spec}
                      zoom={zoom}
                      entry={thumbs[frameName(frame.id, spec.key)]}
                      capturing={running}
                    />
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
