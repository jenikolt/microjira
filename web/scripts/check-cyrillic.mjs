import { readdirSync, readFileSync } from 'node:fs';
import { dirname, join, relative } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

/** A path is checked when it is a TypeScript source file outside the dictionary. */
export function isChecked(relPath) {
  const path = relPath.replaceAll('\\', '/');
  if (!path.startsWith('src/')) {
    return false;
  }
  if (!path.endsWith('.ts') && !path.endsWith('.tsx')) {
    return false;
  }
  if (path.startsWith('src/i18n/') || path.endsWith('.test.tsx')) {
    return false;
  }
  return true;
}

/** One violation per line that holds a Cyrillic character; line and column are 1-based. */
export function findViolations(relPath, text) {
  const violations = [];
  const lines = text.split(/\r?\n/);
  lines.forEach((line, index) => {
    const match = /\p{Script=Cyrillic}/u.exec(line);
    if (match !== null) {
      violations.push({ path: relPath, line: index + 1, column: match.index + 1 });
    }
  });
  return violations;
}

function* walk(dir) {
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) {
      yield* walk(path);
    } else if (entry.isFile()) {
      yield path;
    }
  }
}

function main() {
  const webRoot = join(dirname(fileURLToPath(import.meta.url)), '..');
  const srcDir = join(webRoot, 'src');
  const found = [];
  for (const file of walk(srcDir)) {
    const relPath = relative(webRoot, file).replaceAll('\\', '/');
    if (!isChecked(relPath)) {
      continue;
    }
    found.push(...findViolations(relPath, readFileSync(file, 'utf8')));
  }
  for (const violation of found) {
    process.stderr.write(
      `${violation.path}:${violation.line}:${violation.column}: Cyrillic outside src/i18n (A-14.9)\n`,
    );
  }
  process.exitCode = found.length > 0 ? 1 : 0;
}

if (process.argv[1] !== undefined && import.meta.url === pathToFileURL(process.argv[1]).href) {
  main();
}
