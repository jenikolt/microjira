import { writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

/** The line on stderr when the build has no version string (034). */
export const missingVersionMessage = 'VITE_APP_VERSION is not set: run go tool task build';

/**
 * Writes `version.txt` into distDir with the trimmed value and no trailing newline.
 * A missing or blank value throws and writes no file.
 */
export function writeStamp(distDir, value) {
  const stamp = (value ?? '').trim();
  if (stamp === '') {
    throw new Error(missingVersionMessage);
  }
  writeFileSync(join(distDir, 'version.txt'), stamp);
  return stamp;
}

function main() {
  const distDir = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
  try {
    writeStamp(distDir, process.env.VITE_APP_VERSION);
    process.exitCode = 0;
  } catch (err) {
    process.stderr.write(`${err instanceof Error ? err.message : String(err)}\n`);
    process.exitCode = 1;
  }
}

if (process.argv[1] !== undefined && import.meta.url === pathToFileURL(process.argv[1]).href) {
  main();
}
