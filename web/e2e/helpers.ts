import {
  type APIRequestContext,
  type APIResponse,
  type Locator,
  type Page,
  request,
} from '@playwright/test';
import type {
  Agenda,
  ArchivePage,
  Attachment,
  Board,
  Project,
  Settings,
  SettingsPatch,
  Task,
  TaskPatch,
} from '../src/api/gen/model';
import { authFile, baseURL, type InstanceName } from './instances';

/** The API of one logged-in Instance (task 032, Contracts / API). */
export interface Api {
  projectId(name: string): Promise<number>;
  columnId(project: string, column: string): Promise<number>;
  taskId(project: string, title: string): Promise<number>;
  archivedTaskId(project: string, title: string): Promise<number>;
  task(id: number): Promise<Task>;
  patchTask(id: number, body: TaskPatch): Promise<Task>;
  patchSettings(body: SettingsPatch): Promise<Settings>;
  agendaTaskIds(): Promise<number[]>;
  completeTask(id: number): Promise<Task>;
  attachments(taskId: number): Promise<Attachment[]>;
  dispose(): Promise<void>;
}

/** Any status but the expected one fails with the status and the body. */
async function expectStatus<T>(response: APIResponse, status: number, what: string): Promise<T> {
  if (response.status() !== status) {
    throw new Error(`${what}: ${response.status()} ${await response.text()}`);
  }

  return (await response.json()) as T;
}

/**
 * apiFor answers the API helpers of a logged-in Instance. The request context
 * starts on the first call, with the storage state that global setup stored.
 */
export function apiFor(name: InstanceName): Api {
  let context: Promise<APIRequestContext> | undefined;
  const ctx = (): Promise<APIRequestContext> => {
    context ??= request.newContext({ baseURL: baseURL(name), storageState: authFile(name) });
    return context;
  };

  const get = async <T>(url: string, what: string): Promise<T> =>
    expectStatus<T>(await (await ctx()).get(url), 200, what);

  const projectId = async (project: string): Promise<number> => {
    const projects = await get<Project[]>('/api/v1/projects', 'listProjects');
    const found = projects.find((candidate) => candidate.name === project);
    if (found === undefined) {
      throw new Error(`no Project «${project}»`);
    }

    return found.id;
  };

  const board = async (project: string): Promise<Board> =>
    get<Board>(`/api/v1/projects/${await projectId(project)}/board`, 'getBoard');

  return {
    projectId,
    async columnId(project, column) {
      const found = (await board(project)).columns.find((candidate) => candidate.name === column);
      if (found === undefined) {
        throw new Error(`no Column «${column}» in «${project}»`);
      }

      return found.id;
    },
    async taskId(project, title) {
      const found = (await board(project)).cards.find((candidate) => candidate.title === title);
      if (found === undefined) {
        throw new Error(`no Card «${title}» in «${project}»`);
      }

      return found.id;
    },
    async archivedTaskId(project, title) {
      const page = await get<ArchivePage>(
        `/api/v1/projects/${await projectId(project)}/archive`,
        'listArchive',
      );
      const found = page.items.find((candidate) => candidate.title === title);
      if (found === undefined) {
        throw new Error(`no Archived Task «${title}» in «${project}»`);
      }

      return found.id;
    },
    task: (id) => get<Task>(`/api/v1/tasks/${id}`, 'getTask'),
    async patchTask(id, body) {
      return expectStatus<Task>(
        await (await ctx()).patch(`/api/v1/tasks/${id}`, { data: body }),
        200,
        'updateTask',
      );
    },
    async patchSettings(body) {
      return expectStatus<Settings>(
        await (await ctx()).patch('/api/v1/settings', { data: body }),
        200,
        'updateSettings',
      );
    },
    async agendaTaskIds() {
      const agenda = await get<Agenda>('/api/v1/agenda', 'getAgenda');

      return [...agenda.overdue, ...agenda.today, ...agenda.upcoming].map((item) => item.taskId);
    },
    async completeTask(id) {
      // No body and no Content-Type (A-8).
      return expectStatus<Task>(
        await (await ctx()).post(`/api/v1/tasks/${id}/complete`),
        200,
        'completeTask',
      );
    },
    attachments: (taskId) =>
      get<Attachment[]>(`/api/v1/tasks/${taskId}/attachments`, 'listAttachments'),
    async dispose() {
      if (context !== undefined) {
        await (await context).dispose();
        context = undefined;
      }
    },
  };
}

/** The accessible name of every ⋯ ActionIcon (D2, `common.actions`). */
export const ACTIONS = 'Действия';

/** The nearest Card, Column header or row around `text` that holds a ⋯ (D2). */
export function item(page: Page, text: string): Locator {
  return page
    .getByText(text, { exact: true })
    .locator(`xpath=ancestor::*[.//button[@aria-label="${ACTIONS}"]][1]`);
}

/** The ⋯ inside `scope`. */
export function menuOf(scope: Locator): Locator {
  return scope.getByRole('button', { name: ACTIONS });
}

/** The Project ⋯ in the header. */
export function headerMenu(page: Page): Locator {
  return page.getByRole('banner').getByRole('button', { name: ACTIONS });
}

/** The mobile Burger «Меню» (003); never a ⋯. */
export function burger(page: Page): Locator {
  return page.getByRole('banner').getByRole('button', { name: 'Меню' });
}

/** Today in `tz` as `YYYY-MM-DD`. */
export function todayIn(tz: string): string {
  return new Intl.DateTimeFormat('en-CA', { timeZone: tz }).format(new Date());
}

function parseDate(date: string): number {
  const [year, month, day] = date.split('-').map(Number);

  return Date.UTC(year, month - 1, day);
}

/** `date` plus `n` days, both `YYYY-MM-DD`. */
export function addDays(date: string, n: number): string {
  return new Date(parseDate(date) + n * 86_400_000).toISOString().slice(0, 10);
}

/** The ISO week of `date` (`YYYY-MM-DD`) as `YYYY-Www`. */
export function isoWeek(date: string): string {
  const day = new Date(parseDate(date));
  const dow = day.getUTCDay() || 7;
  const thursday = day.getTime() + (4 - dow) * 86_400_000;
  const year = new Date(thursday).getUTCFullYear();
  const week = 1 + Math.floor((thursday - Date.UTC(year, 0, 1)) / 604_800_000);

  return `${year}-W${String(week).padStart(2, '0')}`;
}

/** A 1×1 PNG: Go sniffs `image/png` and `DecodeConfig` reads 1×1. */
export const PNG_1X1 =
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==';

/**
 * pasteImage dispatches a synthetic paste of `e2e.png` on the Description
 * editor; `navigator.clipboard` is not used (A-8).
 */
export async function pasteImage(page: Page): Promise<void> {
  await page.locator('.ProseMirror').evaluate((editor, base64) => {
    const binary = atob(base64);
    const bytes = new Uint8Array(binary.length);
    for (let index = 0; index < binary.length; index += 1) {
      bytes[index] = binary.charCodeAt(index);
    }

    const clipboardData = new DataTransfer();
    clipboardData.items.add(new File([bytes], 'e2e.png', { type: 'image/png' }));
    editor.dispatchEvent(
      new ClipboardEvent('paste', { clipboardData, bubbles: true, cancelable: true }),
    );
  }, PNG_1X1);
}
