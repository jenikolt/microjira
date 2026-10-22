import type { ProjectColor } from '../api/gen/model/projectColor';

/** Brief §3.2: a Project dot or swatch reads the glass `--mj-dot-<color>`, light and dark. */
export function projectColorVar(color: ProjectColor): string {
  return `var(--mj-dot-${color})`;
}
