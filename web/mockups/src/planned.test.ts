import { existsSync, mkdirSync, mkdtempSync, readdirSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join, relative, resolve } from 'node:path';
import ts from 'typescript';
import { build, normalizePath, type Rolldown } from 'vite';
import { afterEach, describe, expect, it } from 'vitest';
import { plannedDir, plannedOverrides, srcDir } from '../../vite.mockups.config.ts';

/**
 * The guard of the planned overrides (task 044, ADR 0008): a file under
 * `web/mockups/planned/src/<path>` replaces `web/src/<path>` in the mockup build
 * only, and it must export every name of the module it replaces, or a product
 * importer of a missing name breaks only in the mockups.
 */

/** Every override file under `dir`. */
function overrideFiles(dir: string): string[] {
  if (!existsSync(dir)) {
    return [];
  }

  return readdirSync(dir, { recursive: true, withFileTypes: true })
    .filter((entry) => entry.isFile() && /\.(ts|tsx)$/.test(entry.name))
    .map((entry) => join(entry.parentPath, entry.name));
}

/**
 * missingExports answers, per override, the export names (values and types) of
 * the replaced product module that the override does not export. The
 * TypeScript checker follows `export *` and `@product/` like the build does.
 */
function missingExports(overrides: string[]): Map<string, string[]> {
  const pairs = overrides.map((override) => ({
    override,
    original: resolve(srcDir, relative(plannedDir, override)),
  }));
  const program = ts.createProgram(
    pairs.flatMap((pair) => [pair.original, pair.override]),
    {
      target: ts.ScriptTarget.ES2023,
      module: ts.ModuleKind.ESNext,
      moduleResolution: ts.ModuleResolutionKind.Bundler,
      jsx: ts.JsxEmit.ReactJSX,
      allowImportingTsExtensions: true,
      allowArbitraryExtensions: true,
      noEmit: true,
      skipLibCheck: true,
      types: ['vite/client'],
      paths: { '@product/*': [`${normalizePath(srcDir)}/*`] },
    },
  );
  const checker = program.getTypeChecker();

  function exportNames(file: string): string[] {
    const source = program.getSourceFile(file);
    if (source === undefined) {
      throw new Error(`${file} is not in the program`);
    }
    const symbol = checker.getSymbolAtLocation(source);
    return symbol === undefined ? [] : checker.getExportsOfModule(symbol).map((item) => item.name);
  }

  const result = new Map<string, string[]>();

  for (const { override, original } of pairs) {
    if (!existsSync(original)) {
      result.set(override, [`(no product module ${relative(srcDir, original)})`]);
      continue;
    }

    const provided = new Set(exportNames(override));
    const missing = exportNames(original).filter((name) => !provided.has(name));

    if (missing.length > 0) {
      result.set(override, missing);
    }
  }

  return result;
}

/** The product module the test overrides, and its override path. */
const target = 'lib/duration.ts';
const testOverride = resolve(plannedDir, target);
const marker = 'planned-override-guard-044';

/** The folders the test created, removed again after each test. */
let createdDirs: string[] = [];

function writeTestOverride(content: string): void {
  expect(existsSync(testOverride), `${testOverride} exists already`).toBe(false);

  const missingDirs: string[] = [];
  for (let dir = dirname(testOverride); !existsSync(dir); dir = dirname(dir)) {
    missingDirs.push(dir);
  }
  createdDirs = missingDirs;

  mkdirSync(dirname(testOverride), { recursive: true });
  writeFileSync(testOverride, content);
}

afterEach(() => {
  rmSync(testOverride, { force: true });
  for (const dir of createdDirs) {
    rmSync(dir, { recursive: true, force: true });
  }
  createdDirs = [];
});

/** buildEntry builds one entry with the planned override resolver and answers the code. */
async function buildEntry(entryCode: string): Promise<string> {
  const dir = mkdtempSync(join(tmpdir(), 'mj-planned-'));

  try {
    const entry = join(dir, 'entry.ts');
    writeFileSync(entry, entryCode);

    const output = (await build({
      configFile: false,
      logLevel: 'silent',
      plugins: [plannedOverrides()],
      build: {
        write: false,
        minify: false,
        lib: { entry, formats: ['es'], fileName: 'entry' },
      },
    })) as Rolldown.RolldownOutput[];

    return output
      .flatMap((item) => item.output)
      .map((chunk) => (chunk.type === 'chunk' ? chunk.code : ''))
      .join('\n');
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
}

describe('planned overrides', () => {
  it('export every name of the product module they replace', () => {
    const missing = missingExports(overrideFiles(plannedDir));

    expect(Object.fromEntries(missing)).toEqual({});
  });

  it('replace their product module in the mockup build', async () => {
    const entryCode = `export * from '${normalizePath(resolve(srcDir, target))}';\n`;

    expect(await buildEntry(entryCode)).not.toContain(marker);

    writeTestOverride(
      `export * from '@product/${target}';\nexport const plannedMarker = '${marker}';\n`,
    );

    const code = await buildEntry(entryCode);
    expect(code).toContain(marker);
    // The override re-exports the original through `@product/`.
    expect(code).toContain('function formatDuration');
    expect(missingExports([testOverride]).size).toBe(0);
  });

  it('fail the guard for an override with a missing export', () => {
    writeTestOverride(`export const plannedMarker = '${marker}';\n`);

    const missing = missingExports([testOverride]).get(testOverride) ?? [];

    expect(missing).toContain('formatDuration');
    expect(missing).toContain('parseDuration');
  });
});
