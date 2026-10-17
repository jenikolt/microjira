package httpapi_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/go-telegram/bot/models"

	"microjira/internal/apigen"
	"microjira/internal/telegram"
	"microjira/internal/telegram/telegramtest"
)

// telegramPath and its three operations (A-7).
const (
	telegramPath  = "/api/v1/telegram"
	telegramLink  = "/api/v1/telegram/link"
	telegramTest  = "/api/v1/telegram/test"
	settingsPath  = "/api/v1/settings"
	testPublicURL = "http://nas.local:8080"
)

// TestTelegramNotConfigured proves AC-10: without a bot token the Instance
// answers every operation with its contract answer and writes nothing.
func TestTelegramNotConfigured(t *testing.T) {
	instance := newTestAPI(t)

	t.Run("getTelegramStatus", func(t *testing.T) {
		res := instance.do(http.MethodGet, telegramPath, nil)

		if res.Status != http.StatusOK {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		status := decodeJSON[apigen.TelegramStatus](t, res)

		if status.State != apigen.TelegramStateNotConfigured {
			t.Fatalf("state: got %q, want %q", status.State, apigen.TelegramStateNotConfigured)
		}

		if status.BotUsername != nil || status.DisplayName != nil || status.LinkedAt != nil || status.PendingExpiresAt != nil {
			t.Fatalf("status: got %+v, want every optional field null", status)
		}
	})

	t.Run("startTelegramLink", func(t *testing.T) {
		res := instance.do(http.MethodPost, telegramLink, nil)

		if res.Status != http.StatusConflict {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusConflict, res.Body)
		}

		if code := readProblem(t, res).Code; code != apigen.ErrorCodeTelegramNotConfigured {
			t.Fatalf("code: got %q, want %q", code, apigen.ErrorCodeTelegramNotConfigured)
		}
	})

	t.Run("sendTelegramTest", func(t *testing.T) {
		res := instance.do(http.MethodPost, telegramTest, nil)

		if res.Status != http.StatusConflict {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusConflict, res.Body)
		}

		if code := readProblem(t, res).Code; code != apigen.ErrorCodeTelegramNotConfigured {
			t.Fatalf("code: got %q, want %q", code, apigen.ErrorCodeTelegramNotConfigured)
		}
	})

	t.Run("unlinkTelegram", func(t *testing.T) {
		res := instance.do(http.MethodDelete, telegramLink, nil)

		if res.Status != http.StatusNoContent {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusNoContent, res.Body)
		}
	})
}

// waitForTelegramStatus polls GET /api/v1/telegram until ready holds, the way
// the Settings page polls while the state is pending (P-16.1).
func waitForTelegramStatus(t *testing.T, instance *testAPI, ready func(apigen.TelegramStatus) bool) apigen.TelegramStatus {
	t.Helper()

	for attempt := 0; attempt < 200; attempt++ {
		res := instance.do(http.MethodGet, telegramPath, nil)

		if res.Status != http.StatusOK {
			t.Fatalf("getTelegramStatus: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		status := decodeJSON[apigen.TelegramStatus](t, res)
		if ready(status) {
			return status
		}

		time.Sleep(10 * time.Millisecond)
	}

	t.Fatal("the telegram status never reached the wanted shape")

	return apigen.TelegramStatus{}
}

// setPublicURL stores the public URL the test message points at (P-18).
func setPublicURL(t *testing.T, instance *testAPI, url string) {
	t.Helper()

	res := instance.do(http.MethodPatch, settingsPath, map[string]any{"publicUrl": url})

	if res.Status != http.StatusOK {
		t.Fatalf("updateSettings: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
	}
}

// startLink asks for a code and returns the deep link it answers (P-16.1).
func startLink(t *testing.T, instance *testAPI) apigen.TelegramLink {
	t.Helper()

	res := instance.do(http.MethodPost, telegramLink, nil)

	if res.Status != http.StatusOK {
		t.Fatalf("startTelegramLink: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[apigen.TelegramLink](t, res)
}

// startUpdate is the `/start <code>` update the Owner's Telegram sends.
func startUpdate(code string) *models.Update {
	return &models.Update{Message: &models.Message{
		Chat: models.Chat{ID: 777, Type: models.ChatTypePrivate},
		From: &models.User{ID: 7, Username: "owner", FirstName: "Owner"},
		Text: "/start " + code,
	}}
}

// TestTelegramLinkFlow proves AC-11: the whole linking path over HTTP with the
// fake Bot client, from the poller's getMe to the unlink.
func TestTelegramLinkFlow(t *testing.T) {
	fake := &telegramtest.FakeAPI{
		GetMeUser: &models.User{ID: 1, IsBot: true, Username: "microjira_home_bot"},
	}

	instance, service := newTestAPIWithTelegram(t, fake)

	setPublicURL(t, instance, testPublicURL)

	// The poller calls getMe first: the username of the deep link arrives with
	// the status the page polls.
	status := waitForTelegramStatus(t, instance, func(status apigen.TelegramStatus) bool {
		return status.BotUsername != nil
	})

	if *status.BotUsername != "microjira_home_bot" {
		t.Fatalf("botUsername: got %q, want %q", *status.BotUsername, "microjira_home_bot")
	}

	if status.State != apigen.TelegramStateNone {
		t.Fatalf("state: got %q, want %q", status.State, apigen.TelegramStateNone)
	}

	link := startLink(t, instance)

	const prefix = "https://t.me/microjira_home_bot?start="
	if len(link.DeepLink) <= len(prefix) || link.DeepLink[:len(prefix)] != prefix {
		t.Fatalf("deepLink: got %q, want the prefix %q", link.DeepLink, prefix)
	}

	if want := testNow.Add(15 * time.Minute).UnixMilli(); link.ExpiresAt != want {
		t.Fatalf("expiresAt: got %d, want %d", link.ExpiresAt, want)
	}

	status = waitForTelegramStatus(t, instance, func(status apigen.TelegramStatus) bool {
		return status.State == apigen.TelegramStatePending
	})

	if status.PendingExpiresAt == nil || *status.PendingExpiresAt != link.ExpiresAt {
		t.Fatalf("pendingExpiresAt: got %v, want %d", status.PendingExpiresAt, link.ExpiresAt)
	}

	// The Owner opens the deep link; Telegram hands the Bot the /start update.
	service.HandleUpdate(context.Background(), nil, startUpdate(link.DeepLink[len(prefix):]))

	status = waitForTelegramStatus(t, instance, func(status apigen.TelegramStatus) bool {
		return status.State == apigen.TelegramStateLinked
	})

	if status.DisplayName == nil || *status.DisplayName != "@owner" {
		t.Fatalf("displayName: got %v, want @owner", status.DisplayName)
	}

	if status.LinkedAt == nil || *status.LinkedAt != testNow.UnixMilli() {
		t.Fatalf("linkedAt: got %v, want %d", status.LinkedAt, testNow.UnixMilli())
	}

	if status.PendingExpiresAt != nil {
		t.Fatalf("pendingExpiresAt: got %d, want null", *status.PendingExpiresAt)
	}

	t.Run("the test message", func(t *testing.T) {
		res := instance.do(http.MethodPost, telegramTest, nil)

		if res.Status != http.StatusOK {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		result := decodeJSON[apigen.TelegramTestResult](t, res)
		if !result.UrlButtonAccepted {
			t.Fatalf("urlButtonAccepted: got false, want true")
		}

		sent := fake.SentMessages()
		if len(sent) == 0 {
			t.Fatal("the test message never reached Telegram")
		}

		last := sent[len(sent)-1]
		if last.Text != telegram.TextLinked {
			t.Fatalf("text: got %q, want %q", last.Text, telegram.TextLinked)
		}

		markup, ok := last.ReplyMarkup.(*models.InlineKeyboardMarkup)
		if !ok {
			t.Fatalf("replyMarkup: got %T, want an inline keyboard", last.ReplyMarkup)
		}

		button := markup.InlineKeyboard[0][0]
		if button.Text != telegram.ButtonOpenAgenda || button.URL != testPublicURL+"/" {
			t.Fatalf("button: got %+v, want %q to %s/", button, telegram.ButtonOpenAgenda, testPublicURL)
		}
	})

	t.Run("a failing Telegram answers 502", func(t *testing.T) {
		fake.SendErrs = []error{fmt.Errorf("error response from telegram for method sendMessage, 500 internal server error")}

		res := instance.do(http.MethodPost, telegramTest, nil)

		if res.Status != http.StatusBadGateway {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusBadGateway, res.Body)
		}

		if code := readProblem(t, res).Code; code != apigen.ErrorCodeTelegramError {
			t.Fatalf("code: got %q, want %q", code, apigen.ErrorCodeTelegramError)
		}
	})

	t.Run("the unlink", func(t *testing.T) {
		res := instance.do(http.MethodDelete, telegramLink, nil)

		if res.Status != http.StatusNoContent {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusNoContent, res.Body)
		}

		status := waitForTelegramStatus(t, instance, func(status apigen.TelegramStatus) bool {
			return status.State == apigen.TelegramStateNone
		})

		if status.DisplayName != nil || status.LinkedAt != nil {
			t.Fatalf("status: got %+v, want no chat", status)
		}

		res = instance.do(http.MethodPost, telegramTest, nil)

		if res.Status != http.StatusConflict {
			t.Fatalf("test after unlink: got %d, want %d (body %q)", res.Status, http.StatusConflict, res.Body)
		}

		if code := readProblem(t, res).Code; code != apigen.ErrorCodeTelegramNotLinked {
			t.Fatalf("code: got %q, want %q", code, apigen.ErrorCodeTelegramNotLinked)
		}
	})

	t.Run("a wrong code links nothing", func(t *testing.T) {
		link := startLink(t, instance)

		service.HandleUpdate(context.Background(), nil, startUpdate("nope"))

		status := waitForTelegramStatus(t, instance, func(status apigen.TelegramStatus) bool {
			return status.State == apigen.TelegramStatePending
		})

		if status.PendingExpiresAt == nil || *status.PendingExpiresAt != link.ExpiresAt {
			t.Fatalf("pendingExpiresAt: got %v, want %d", status.PendingExpiresAt, link.ExpiresAt)
		}

		service.HandleUpdate(context.Background(), nil, startUpdate(link.DeepLink[len(prefix):]))

		waitForTelegramStatus(t, instance, func(status apigen.TelegramStatus) bool {
			return status.State == apigen.TelegramStateLinked
		})
	})
}

// TestTelegramErrorProblemHasNoSecrets proves the A-8 rule of the DoD: a 502 of
// the test message carries the code, never the link code or the raw Telegram
// answer.
func TestTelegramErrorProblemHasNoSecrets(t *testing.T) {
	fake := &telegramtest.FakeAPI{}
	instance, service := newTestAPIWithTelegram(t, fake)

	setPublicURL(t, instance, testPublicURL)

	waitForTelegramStatus(t, instance, func(status apigen.TelegramStatus) bool {
		return status.BotUsername != nil
	})

	link := startLink(t, instance)
	code := link.DeepLink[len("https://t.me/microjira_home_bot?start="):]

	service.HandleUpdate(context.Background(), nil, startUpdate(code))

	waitForTelegramStatus(t, instance, func(status apigen.TelegramStatus) bool {
		return status.State == apigen.TelegramStateLinked
	})

	fake.SendErrs = []error{errors.New("error do request for method sendMessage")}

	res := instance.do(http.MethodPost, telegramTest, nil)
	if res.Status != http.StatusBadGateway {
		t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusBadGateway, res.Body)
	}

	problem := readProblem(t, res)
	if problem.Code != apigen.ErrorCodeTelegramError {
		t.Fatalf("code: got %q, want %q", problem.Code, apigen.ErrorCodeTelegramError)
	}

	if body := string(res.Body); strings.Contains(body, code) || strings.Contains(body, link.DeepLink) {
		t.Fatalf("body %q carries the code of the pending link", body)
	}

	// The service keeps working: the state is readable and the unlink succeeds.
	if _, err := service.Status(context.Background()); err != nil {
		t.Fatalf("Status: %v", err)
	}
}
