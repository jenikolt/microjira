import { type BrowserContext, expect, type Locator, type Page } from '@playwright/test';
import { type Api, addDays, burger, headerMenu, isoWeek, item, menuOf, todayIn } from './helpers';

/**
 * The frame manifest of the screenshot spec (task 032, A-15): one entry per
 * built row of the `docs/design/README.md` frame table (brief §13), in its
 * order, with the variants of its Files column. `run` reaches the state of the
 * frame on the real binary and waits for its Ready locator. The mockup
 * registry `web/mockups/src/frames/` holds the same reach steps against the
 * fixture API; it is read, never imported.
 */

/** D/M = desktop 1440×900 / mobile 390×844; L/D = light / dark. */
export type Variant = 'D/L' | 'D/D' | 'M/L' | 'M/D';

/**
 * The planned phases the product has built (A-15). The web task of phase X
 * adds `'X'` here together with the frames of that phase.
 */
export const BUILT_PHASES: string[] = [];

export interface FrameRun {
  page: Page;
  context: BrowserContext;
  api: Api;
  mobile: boolean;
  /** Runs `fn` after the screenshot, before the context closes (frame 25). */
  afterShot(fn: () => void): void;
}

export interface Frame {
  id: string;
  variants: Variant[];
  instance: 'screens' | 'fresh' | 'throttle';
  auth: boolean;
  /** Changes server state: runs after every other frame. */
  destructive?: true;
  fullPage?: true;
  timezoneId?: string;
  run(f: FrameRun): Promise<void>;
}

const WRONG_PASSWORD = 'wrong-password';

/** The first match of `locator` is visible. */
async function ready(locator: Locator, timeout?: number): Promise<void> {
  await expect(locator.first()).toBeVisible({ timeout });
}

function text(page: Page, value: string | RegExp): Locator {
  return page.getByText(value, typeof value === 'string' ? { exact: true } : undefined);
}

function menuitem(page: Page, name: string): Locator {
  return page.getByRole('menuitem', { name, exact: true });
}

async function project(page: Page, api: Api, name: string, query = ''): Promise<void> {
  await page.goto(`/projects/${await api.projectId(name)}${query}`);
}

/** Opens the Task `title` of `projectName` in the Task modal over its Board. */
async function taskModal(page: Page, api: Api, projectName: string, title: string): Promise<void> {
  const id = await api.taskId(projectName, title);
  await project(page, api, projectName, `?task=${id}`);
}

/** The ⋯ menu of the Column `column` on a desktop Board. */
async function columnMenu(page: Page, column: string): Promise<void> {
  await menuOf(item(page, column)).click();
}

const LANDING = 'Написать ТЗ на лендинг';
const FAUCET = 'Починить кран на кухне';

async function landing({ page, api }: FrameRun): Promise<void> {
  await taskModal(page, api, 'Работа', LANDING);
  await ready(text(page, 'Осталось 2 ч 15 мин'));
  await ready(page.locator('.ProseMirror img'));
}

async function faucet({ page, api }: FrameRun): Promise<void> {
  await taskModal(page, api, 'Дом', FAUCET);
  await ready(text(page, 'Купить картридж'));
}

/** The Board «Дом» with the Card «Починить кран на кухне» rendered. */
async function homeBoard({ page, api }: FrameRun): Promise<void> {
  await project(page, api, 'Дом');
  await ready(text(page, FAUCET));
}

export const FRAMES: Frame[] = [
  {
    id: '01-login-default',
    variants: ['D/L', 'M/L'],
    instance: 'fresh',
    auth: false,
    async run({ page }) {
      await page.goto('/login');
      await ready(page.getByRole('button', { name: 'Войти' }));
    },
  },
  {
    id: '02-login-error',
    variants: ['D/L'],
    instance: 'fresh',
    auth: false,
    async run({ page }) {
      await page.goto('/login');
      await page.getByLabel('Пароль').fill(WRONG_PASSWORD);
      await page.getByRole('button', { name: 'Войти' }).click();
      await ready(text(page, 'Неверный пароль'));
    },
  },
  {
    id: '03-login-throttled',
    variants: ['D/L'],
    instance: 'throttle',
    auth: false,
    async run({ page }) {
      await page.goto('/login');
      // A-8: 5 failures per IP in 15 minutes; the 6th answers 429.
      for (let attempt = 0; attempt < 6; attempt += 1) {
        await page.getByLabel('Пароль').fill(WRONG_PASSWORD);
        const [response] = await Promise.all([
          page.waitForResponse('**/api/v1/auth/login'),
          page.getByRole('button', { name: 'Войти' }).click(),
        ]);
        await ready(text(page, /^(Неверный пароль|Слишком много попыток)/));
        if (response.status() === 429) {
          break;
        }
      }
      await ready(text(page, /^Слишком много попыток/));
    },
  },
  {
    id: '10-agenda-default',
    variants: ['D/L', 'M/L'],
    instance: 'screens',
    auth: true,
    async run({ page }) {
      await page.goto('/');
      await ready(text(page, 'Купить краску'));
    },
  },
  {
    id: '11-agenda-row-menu',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run({ page }) {
      await page.goto('/');
      const row = item(page, 'Купить краску');
      // A-15: the hover state stays during the capture.
      await row.hover();
      await menuOf(row).click();
      await ready(menuitem(page, 'Готово'));
    },
  },
  {
    id: '12-agenda-empty',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    destructive: true,
    async run({ page, api }) {
      for (const id of await api.agendaTaskIds()) {
        await api.completeTask(id);
      }
      await page.goto('/');
      await ready(text(page, 'Ближайших сроков нет'));
    },
  },
  {
    id: '13-agenda-no-projects',
    variants: ['D/L'],
    instance: 'fresh',
    auth: true,
    async run({ page }) {
      await page.goto('/');
      await ready(text(page, 'Проектов пока нет'));
    },
  },
  {
    id: '20-board-work',
    variants: ['D/L', 'D/D'],
    instance: 'screens',
    auth: true,
    async run({ page, api }) {
      await project(page, api, 'Работа');
      await ready(text(page, 'Подготовить отчёт за квартал'));
    },
  },
  {
    id: '21-board-home',
    variants: ['D/L', 'M/L', 'M/D'],
    instance: 'screens',
    auth: true,
    async run({ page, api, mobile }) {
      await project(page, api, 'Дом');
      if (mobile) {
        await expect(page.getByRole('tab', { name: /^Сделать/ })).toHaveAttribute(
          'aria-selected',
          'true',
        );
        await ready(text(page, 'Разобрать балкон'));
      } else {
        await ready(text(page, FAUCET));
      }
    },
  },
  {
    id: '22-board-renovation',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run({ page, api }) {
      await project(page, api, 'Ремонт');
      await ready(text(page, 'Демонтаж старой плитки'));
    },
  },
  {
    id: '23-board-filter-overdue',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run({ page, api }) {
      await project(page, api, 'Дом', '?due=overdue');
      await ready(text(page, 'Сбросьте фильтр, чтобы перетаскивать задачи'));
    },
  },
  {
    id: '24-board-search-empty',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run({ page, api }) {
      await project(page, api, 'Дом', `?q=${encodeURIComponent('пылесос')}`);
      await ready(text(page, 'Ничего не найдено'));
    },
  },
  {
    id: '25-board-loading',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run({ page, api, afterShot }) {
      let release = (): void => {};
      const released = new Promise<void>((resolve) => {
        release = resolve;
      });
      afterShot(release);
      await page.route('**/api/v1/projects/*/board', async (route) => {
        await released;
        await route.continue().catch(() => {});
      });
      await project(page, api, 'Работа');
      await ready(page.locator('.mantine-Skeleton-root'));
    },
  },
  {
    id: '26-board-error',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run({ page, api }) {
      await page.route('**/api/v1/projects/*/board', (route) =>
        route.fulfill({
          status: 500,
          contentType: 'application/problem+json',
          body: '{"type":"about:blank","title":"Internal Server Error","status":500,"code":"internal"}',
        }),
      );
      await project(page, api, 'Работа');
      await ready(text(page, 'Не удалось загрузить доску'), 20_000);
    },
  },
  {
    id: '27-board-quick-add',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run(f) {
      await homeBoard(f);
      await f.page.getByRole('button', { name: 'Добавить задачу' }).first().click();
      await expect(f.page.getByPlaceholder('Название')).toBeFocused();
    },
  },
  {
    id: '28-board-column-menu',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run(f) {
      await homeBoard(f);
      await columnMenu(f.page, 'Готово');
      await ready(menuitem(f.page, 'Переименовать'));
    },
  },
  {
    id: '29-board-card-menu',
    variants: ['D/L', 'M/L'],
    instance: 'screens',
    auth: true,
    async run({ page, api, mobile }) {
      await project(page, api, 'Работа');
      if (mobile) {
        await page.getByRole('tab', { name: /^Сделать/ }).click();
        // A mobile Card is `aria-disabled` while drag & drop is off; the tap still opens its ⋯.
        await menuOf(item(page, LANDING)).click({ force: true });
        await ready(text(page, 'Переместить'));
      } else {
        const card = item(page, LANDING);
        await card.hover();
        await menuOf(card).click();
        await menuitem(page, 'Переместить').hover();
      }
      await ready(menuitem(page, 'Бэклог'));
    },
  },
  {
    id: '30-board-column-delete',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run(f) {
      await homeBoard(f);
      await columnMenu(f.page, 'Сделать');
      await menuitem(f.page, 'Удалить').click();
      await ready(text(f.page, 'Удалить колонку?'));
    },
  },
  {
    id: '31-board-final-confirm',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run(f) {
      await homeBoard(f);
      await columnMenu(f.page, 'Готово');
      await f.page.getByRole('menuitemcheckbox', { name: 'Финальная колонка' }).click();
      await ready(f.page.getByRole('button', { name: 'Подтвердить' }));
    },
  },
  {
    id: '32-board-archive-all',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run(f) {
      await homeBoard(f);
      await columnMenu(f.page, 'Готово');
      await menuitem(f.page, 'Архивировать все').click();
      await ready(text(f.page, 'Архивировать 1 задачу?'));
    },
  },
  {
    id: '33-board-project-menu',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run(f) {
      await homeBoard(f);
      await headerMenu(f.page).click();
      await ready(menuitem(f.page, 'Редактировать проект'));
    },
  },
  {
    id: '40-project-new',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run({ page }) {
      await page.goto('/');
      await ready(text(page, 'Купить краску'));
      await page
        .getByRole('navigation')
        .getByRole('button', { name: 'Проект', exact: true })
        .click();
      await ready(page.getByRole('dialog', { name: 'Новый проект' }));
    },
  },
  {
    id: '41-project-delete',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run({ page, api }) {
      await project(page, api, 'Ремонт');
      await ready(text(page, 'Демонтаж старой плитки'));
      await headerMenu(page).click();
      await menuitem(page, 'Удалить проект').click();
      await ready(page.getByRole('dialog', { name: 'Удалить проект?' }));
    },
  },
  {
    id: '50-task-modal',
    variants: ['D/L', 'D/D', 'M/L', 'M/D'],
    instance: 'screens',
    auth: true,
    run: landing,
  },
  {
    id: '51-task-modal-checklist',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    run: faucet,
  },
  {
    id: '52-task-deadline-picker',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run(f) {
      await faucet(f);
      await f.page
        .getByRole('dialog')
        .getByRole('button', { name: /Сегодня, 18:00/ })
        .click();
      await ready(text(f.page, 'Указать время'));
    },
  },
  {
    id: '53-task-overrun',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run({ page, api }) {
      await taskModal(page, api, 'Работа', 'Обновить презентацию для клиента');
      await ready(text(page, 'Перерасход 1 ч'));
    },
  },
  {
    id: '54-task-conflict',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    destructive: true,
    async run(f) {
      await landing(f);
      // The second tab saves the Title first.
      const id = await f.api.taskId('Работа', LANDING);
      const task = await f.api.task(id);
      await f.api.patchTask(id, { version: task.version, title: `${LANDING} (v2)` });

      await f.page.getByRole('dialog').locator('[data-field="title"]').click();
      await f.page.keyboard.press('ControlOrMeta+A');
      await f.page.keyboard.type(`${LANDING} для акции`);
      await f.page.keyboard.press('Enter');
      await ready(text(f.page, 'Задача изменена в другом окне'));
    },
  },
  {
    id: '55-task-archived',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run({ page, api }) {
      const id = await api.archivedTaskId('Дом', 'Вызвать мастера по стиральной машине');
      await page.goto(`/projects/${await api.projectId('Дом')}/archive?task=${id}`);
      await ready(text(page, 'Задача в архиве'));
    },
  },
  {
    id: '56-task-lightbox',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run(f) {
      await landing(f);
      // The file name is text only in the Attachments panel.
      await f.page
        .getByRole('dialog')
        .getByText('макет-лендинга.png', { exact: true })
        .locator('xpath=ancestor::*[.//img][1]')
        .locator('img')
        .first()
        .click();
      await ready(f.page.getByRole('dialog', { name: 'макет-лендинга.png' }));
    },
  },
  {
    id: '57-task-delete',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run(f) {
      await landing(f);
      await menuOf(f.page.getByRole('dialog')).click();
      await menuitem(f.page, 'Удалить').click();
      await ready(text(f.page, 'Удалить задачу?'));
    },
  },
  {
    id: '58-task-move-project',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run(f) {
      await landing(f);
      await menuOf(f.page.getByRole('dialog')).click();
      await menuitem(f.page, 'Переместить в проект…').click();
      await ready(f.page.getByRole('dialog', { name: 'Переместить в проект' }));
    },
  },
  {
    id: '59-task-new',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run({ page, api }) {
      await project(page, api, 'Работа');
      await ready(text(page, 'Подготовить отчёт за квартал'));
      await page.getByRole('banner').getByRole('button', { name: 'Новая задача' }).click();
      await ready(page.getByRole('dialog', { name: 'Новая задача' }));
    },
  },
  {
    id: '60-archive-list',
    variants: ['D/L', 'M/L'],
    instance: 'screens',
    auth: true,
    async run({ page, api }) {
      await page.goto(`/projects/${await api.projectId('Дом')}/archive`);
      await ready(text(page, 'Вызвать мастера по стиральной машине'));
    },
  },
  {
    id: '61-archive-empty',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run({ page, api }) {
      await page.goto(`/projects/${await api.projectId('Работа')}/archive`);
      await ready(text(page, 'В архиве пусто'));
    },
  },
  {
    // The current week; brief `2026-W42` is the week of the seed reference now.
    id: '70-timesheet-week',
    variants: ['D/L', 'M/L'],
    instance: 'screens',
    auth: true,
    async run({ page }) {
      await page.goto('/time');
      await ready(text(page, 'Итого за неделю'));
    },
  },
  {
    id: '71-timesheet-empty',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run({ page }) {
      await page.goto(`/time?week=${isoWeek(addDays(todayIn('Europe/Moscow'), 7))}`);
      await ready(text(page, 'За эту неделю записей нет'));
    },
  },
  {
    // A-15: «Последняя копия: нет» is the expected difference from the mockup.
    id: '80-settings',
    variants: ['D/L', 'D/D', 'M/L', 'M/D'],
    instance: 'screens',
    auth: true,
    fullPage: true,
    async run({ page, api }) {
      await api.patchSettings({ publicUrl: 'http://192.168.1.10:8080' });
      await page.goto('/settings');
      await ready(text(page, 'О программе'));
    },
  },
  {
    id: '90-not-found',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run({ page }) {
      await page.goto('/nope');
      await ready(text(page, 'Страница не найдена'));
    },
  },
  {
    id: '91-banner-offline',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run(f) {
      await homeBoard(f);
      await f.context.setOffline(true);
      await f.page.evaluate(() => window.dispatchEvent(new Event('offline')));
      await ready(text(f.page, 'Нет связи с сервером'));
    },
  },
  {
    id: '92-banner-new-version',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    async run({ page, api }) {
      await page.route('**/api/v1/meta', (route) =>
        route.fulfill({ json: { version: 'e2e-new-version', serverTime: Date.now() } }),
      );
      await project(page, api, 'Дом');
      await ready(text(page, 'Доступна новая версия'));
    },
  },
  {
    id: '93-tz-hint',
    variants: ['D/L'],
    instance: 'screens',
    auth: true,
    timezoneId: 'Europe/Berlin',
    async run({ page }) {
      await page.goto('/');
      await ready(text(page, 'Время показано в поясе Europe/Moscow'));
    },
  },
  {
    id: '94-mobile-drawer',
    variants: ['M/L'],
    instance: 'screens',
    auth: true,
    async run({ page }) {
      await page.goto('/');
      await ready(text(page, 'Купить краску'));
      await burger(page).click();
      await ready(page.locator('[role="dialog"]').getByText('Журнал времени', { exact: true }));
    },
  },
];
