import { cleanup, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { describe, expect, it } from 'vitest';
import type { Problem, TelegramStatus } from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { renderWithProviders } from '../../test/render';
import { TelegramSection } from './TelegramSection';

/** The Bot username of the mockups and of the deep link. */
const botUsername = 'microjira_home_bot';

/** The deep link one link request answers, and its expiry. */
const deepLink = 'https://t.me/microjira_home_bot?start=abcdefghijklmnopqrstuvwxyz012345';
const expiresAt = 1791965700000;

/** statusWith builds one Bot status on top of the «no token» answer. */
function statusWith(overrides: Partial<TelegramStatus> = {}): TelegramStatus {
  return {
    state: 'not_configured',
    botUsername: null,
    displayName: null,
    linkedAt: null,
    pendingExpiresAt: null,
    ...overrides,
  };
}

/** serveStatus answers getTelegramStatus with one fixed status. */
function serveStatus(status: TelegramStatus): void {
  server.use(http.get('/api/v1/telegram', () => HttpResponse.json(status)));
}

/** linkedStatus is the sixth state: a chat is linked to the Bot. */
function linkedStatus(): TelegramStatus {
  return statusWith({
    state: 'linked',
    botUsername,
    displayName: '@owner',
    linkedAt: 1791964800000,
  });
}

/**
 * TelegramSection renders the six states of P-16.1 with the strings and actions
 * of the UI table of the task file (AC-12).
 */
describe('TelegramSection', () => {
  it('renders every state', async () => {
    const cases: Array<{
      state: TelegramStatus;
      texts: string[];
      buttons: string[];
    }> = [
      {
        state: statusWith(),
        texts: [
          'Бот не настроен',
          'Укажите токен в переменной MICROJIRA_TELEGRAM_TOKEN и перезапустите сервер.',
        ],
        buttons: [],
      },
      {
        state: statusWith({ state: 'token_invalid', botUsername }),
        texts: ['Токен недействителен'],
        buttons: [],
      },
      {
        state: statusWith({ state: 'none', botUsername }),
        texts: ['Не подключено'],
        buttons: ['Подключить Telegram'],
      },
      {
        state: statusWith({ state: 'pending', botUsername, pendingExpiresAt: expiresAt }),
        texts: ['Ожидание подключения…'],
        buttons: ['Подключить Telegram'],
      },
      {
        state: linkedStatus(),
        texts: ['Подключено: @owner'],
        buttons: ['Отправить тест', 'Отключить'],
      },
      {
        state: statusWith({ state: 'blocked', botUsername, displayName: '@owner', linkedAt: 1 }),
        texts: ['Бот заблокирован в Telegram'],
        buttons: ['Отключить'],
      },
    ];

    for (const testCase of cases) {
      cleanup();
      serveStatus(testCase.state);
      renderWithProviders(<TelegramSection />);

      expect(
        await screen.findByRole('heading', { level: 2, name: 'Telegram' }),
      ).toBeInTheDocument();

      for (const text of testCase.texts) {
        expect(await screen.findByText(text)).toBeInTheDocument();
      }

      for (const button of testCase.buttons) {
        expect(await screen.findByRole('button', { name: button })).toBeInTheDocument();
      }

      // No action exists that the table does not name.
      expect(screen.queryAllByRole('button')).toHaveLength(testCase.buttons.length);
    }
  });

  /**
   * The phase T settings sit under the actions in the `linked` state only
   * (brief 12.1 #20, task 073 AC-2); the other five states show none.
   */
  it('shows «Задачи из Telegram» only while a chat is linked', async () => {
    const others: TelegramStatus[] = [
      statusWith(),
      statusWith({ state: 'token_invalid', botUsername }),
      statusWith({ state: 'none', botUsername }),
      statusWith({ state: 'pending', botUsername, pendingExpiresAt: expiresAt }),
      statusWith({ state: 'blocked', botUsername, displayName: '@owner', linkedAt: 1 }),
    ];

    for (const status of others) {
      cleanup();
      serveStatus(status);
      renderWithProviders(<TelegramSection />);

      expect(
        await screen.findByRole('heading', { level: 2, name: 'Telegram' }),
      ).toBeInTheDocument();
      // The status line of the state has arrived, so the section is complete.
      await waitFor(() =>
        expect(screen.queryByText(/^Бот|^Токен|^Не подключено|^Ожидание/)).not.toBeNull(),
      );
      expect(screen.queryByText('Задачи из Telegram')).toBeNull();
      expect(screen.queryByRole('combobox')).toBeNull();
    }

    cleanup();
    serveStatus(linkedStatus());
    renderWithProviders(<TelegramSection />);

    const capture = await screen.findByText('Задачи из Telegram');
    const actions = screen.getByRole('button', { name: 'Отключить' });

    // Under the actions.
    expect(actions.compareDocumentPosition(capture) & Node.DOCUMENT_POSITION_FOLLOWING).not.toBe(0);
    expect(screen.getByRole('combobox', { name: 'Проект' })).toBeInTheDocument();
    expect(screen.getByRole('combobox', { name: 'Колонка' })).toBeInTheDocument();
  });

  it('link flow and actions', async () => {
    const user = userEvent.setup();
    const statuses = { current: statusWith({ state: 'none', botUsername }) };

    let tests = 0;
    let unlinks = 0;

    server.use(
      http.get('/api/v1/telegram', () => HttpResponse.json(statuses.current)),
      http.post('/api/v1/telegram/link', () => {
        // The server is pending from now on: the page keeps the deep link.
        statuses.current = statusWith({
          state: 'pending',
          botUsername,
          pendingExpiresAt: expiresAt,
        });

        return HttpResponse.json({ deepLink, expiresAt });
      }),
      http.post('/api/v1/telegram/test', () => {
        tests += 1;

        return HttpResponse.json({ urlButtonAccepted: true });
      }),
      http.delete('/api/v1/telegram/link', () => {
        unlinks += 1;
        statuses.current = statusWith({ state: 'none', botUsername });

        return new HttpResponse(null, { status: 204 });
      }),
    );

    const { container } = renderWithProviders(<TelegramSection />);

    await user.click(await screen.findByRole('button', { name: 'Подключить Telegram' }));

    // The deep link becomes a button, and the QR code of P-16.1 appears.
    const open = await screen.findByRole('link', { name: 'Открыть в Telegram' });
    expect(open).toHaveAttribute('href', deepLink);
    expect(open).toHaveAttribute('target', '_blank');
    expect(open).toHaveAttribute('rel', expect.stringContaining('noopener'));
    expect(container.querySelector('svg[width="160"]')).not.toBeNull();

    // The chat links in Telegram: the actions of the linked state replace it.
    cleanup();
    statuses.current = linkedStatus();
    renderWithProviders(<TelegramSection />);

    await user.click(await screen.findByRole('button', { name: 'Отправить тест' }));

    expect(await screen.findByText('Тестовое сообщение отправлено')).toBeInTheDocument();
    expect(tests).toBe(1);

    await user.click(screen.getByRole('button', { name: 'Отключить' }));

    await waitFor(() => expect(unlinks).toBe(1));
    expect(await screen.findByText('Не подключено')).toBeInTheDocument();
  });

  it('reports a URL button Telegram rejected', async () => {
    const user = userEvent.setup();
    serveStatus(linkedStatus());

    server.use(
      http.post('/api/v1/telegram/test', () => HttpResponse.json({ urlButtonAccepted: false })),
    );

    renderWithProviders(<TelegramSection />);

    await user.click(await screen.findByRole('button', { name: 'Отправить тест' }));

    expect(
      await screen.findByText(
        'Telegram не принимает этот адрес в кнопке — ссылки будут приходить текстом',
      ),
    ).toBeInTheDocument();
  });

  it('reports a failed test message', async () => {
    const user = userEvent.setup();
    serveStatus(linkedStatus());

    const problem: Problem = {
      type: 'about:blank',
      title: 'Bad Gateway',
      status: 502,
      code: 'telegram_error',
    };

    server.use(
      http.post('/api/v1/telegram/test', () =>
        HttpResponse.json(problem, {
          status: 502,
          headers: { 'Content-Type': 'application/problem+json' },
        }),
      ),
    );

    renderWithProviders(<TelegramSection />);

    await user.click(await screen.findByRole('button', { name: 'Отправить тест' }));

    expect(await screen.findByText('Не удалось отправить тестовое сообщение')).toBeInTheDocument();
  });

  /**
   * The page checks the status every two seconds while the state is pending, and
   * stops as soon as the chat is linked (P-16.1, AC-13).
   */
  it('polls while pending and stops at linked', async () => {
    let polls = 0;

    server.use(
      http.get('/api/v1/telegram', () => {
        polls += 1;

        // The first answer is pending; the poll of the next interval finds the
        // chat linked, which is the moment the chat accepted the code.
        return HttpResponse.json(
          polls === 1
            ? statusWith({ state: 'pending', botUsername, pendingExpiresAt: expiresAt })
            : linkedStatus(),
        );
      }),
    );

    const started = performance.now();

    renderWithProviders(<TelegramSection />);

    expect(await screen.findByText('Ожидание подключения…')).toBeInTheDocument();

    // The linked state can only arrive through the 2 s poll.
    expect(
      await screen.findByRole('button', { name: 'Отправить тест' }, { timeout: 3000 }),
    ).toBeInTheDocument();

    expect(polls).toBe(2);
    expect(performance.now() - started).toBeGreaterThanOrEqual(1900);

    // No third request: the state is no longer pending.
    await new Promise((resolve) => {
      setTimeout(resolve, 2100);
    });

    expect(polls).toBe(2);
  }, 15000);
});
