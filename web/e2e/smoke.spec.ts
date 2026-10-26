import { expect, test } from '@playwright/test';
import { apiFor, item, pasteImage } from './helpers';
import { authFile, baseURL, PASSWORD } from './instances';

/**
 * The four seam flows of A-15 (task 032): the embedded SPA with the session
 * cookie, drag & drop with real pointer events, a pasted image upload and a
 * deep link. Each flow that needs a Task uses its own seed Task of «Дом», so
 * the order does not matter. Everything else is proven by a lower layer.
 */
const base = baseURL('smoke');
const api = apiFor('smoke');

test.use({ baseURL: base, storageState: authFile('smoke') });

test.afterAll(async () => {
  await api.dispose();
});

test.describe('logged out', () => {
  test.use({ storageState: { cookies: [], origins: [] } });

  test('login redirects to /login and back', async ({ page }) => {
    await page.goto('/');
    await expect(page).toHaveURL(/\/login\?next=/);

    await page.getByLabel('Пароль').fill(PASSWORD);
    await page.getByRole('button', { name: 'Войти' }).click();

    await expect(page).toHaveURL(`${base}/`);
    await expect(page.getByRole('heading', { name: 'Сроки' })).toBeVisible();
  });
});

test('drag a Card into the Final column', async ({ page }) => {
  const homeId = await api.projectId('Дом');
  const doneId = await api.columnId('Дом', 'Готово');
  const taskId = await api.taskId('Дом', 'Записаться к стоматологу');

  await page.goto(`/projects/${homeId}`);
  const card = item(page, 'Записаться к стоматологу');
  const target = page.getByText('Готово', { exact: true });
  await expect(card).toBeVisible();
  await expect(target).toBeVisible();

  const from = await card.boundingBox();
  const to = await target.boundingBox();
  if (from === null || to === null) {
    throw new Error('the Card or the «Готово» header has no box');
  }

  const startX = from.x + from.width / 2;
  const startY = from.y + from.height / 2;
  await page.mouse.move(startX, startY);
  await page.mouse.down();
  // dnd-kit's PointerSensor starts only after real intermediate moves.
  await page.mouse.move(startX + 10, startY, { steps: 5 });
  await page.mouse.move(to.x + to.width / 2, to.y + to.height / 2 + 80, { steps: 20 });
  await page.mouse.up();

  await expect
    .poll(async () => {
      const task = await api.task(taskId);
      return { columnId: task.columnId, completed: task.completedAt !== null };
    })
    .toEqual({ columnId: doneId, completed: true });
});

test('paste an image into the Description', async ({ page }) => {
  const homeId = await api.projectId('Дом');
  const taskId = await api.taskId('Дом', 'Разобрать балкон');

  await page.goto(`/projects/${homeId}?task=${taskId}`);
  const editor = page.locator('.ProseMirror');
  await editor.click();
  await pasteImage(page);

  await expect(page.locator('.ProseMirror img[src^="/api/v1/attachments/"]')).toBeVisible();
  await expect.poll(async () => (await api.attachments(taskId)).length).toBe(1);
});

test('deep link /tasks/:id opens the modal', async ({ page }) => {
  const homeId = await api.projectId('Дом');
  const taskId = await api.taskId('Дом', 'Починить кран на кухне');

  await page.goto(`/tasks/${taskId}`);

  await expect(page).toHaveURL(new RegExp(`/projects/${homeId}\\?task=${taskId}$`));
  await expect(page.getByRole('dialog').getByText('Починить кран на кухне').first()).toBeVisible();
});
