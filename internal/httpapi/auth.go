// auth.go implements the four auth operations of A-8 and P-17: login with the
// Owner password, logout, logoutAll and getSession.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"

	"microjira/internal/apigen"
	"microjira/internal/auth"
	"microjira/internal/security"
)

// Login checks the Owner password of the Instance and starts a session (P-17,
// A-8). The request validator answers a missing or empty password with 400
// before this handler runs, so a wrong password is the only 401 here; a
// throttled IP never reaches the password check.
func (s *Server) Login(ctx context.Context, request apigen.LoginRequestObject) (apigen.LoginResponseObject, error) {
	client := security.ClientFromContext(ctx)

	if seconds, blocked := s.auth.Throttle().Blocked(client.IP); blocked {
		return nil, TooManyAttempts(seconds)
	}

	password := ""
	if request.Body != nil {
		password = request.Body.Password
	}

	if !s.auth.CheckPassword(password) {
		s.auth.Throttle().Fail(client.IP)
		// The IP is not a secret, and the line holds no password (A-8).
		slog.WarnContext(ctx, "login failed", "ip", client.IP.String())

		return nil, NewError(http.StatusUnauthorized, apigen.ErrorCodeInvalidPassword)
	}

	// A client that proved the password is trusted until restart (A-8).
	s.auth.Throttle().Trust(client.IP)

	token, err := s.auth.CreateSession(ctx)
	if err != nil {
		return nil, s.internalError(ctx, err)
	}

	cookie := s.auth.SessionCookie(token, client.HTTPS)

	return apigen.Login204Response{
		Headers: apigen.Login204ResponseHeaders{SetCookie: cookie.String()},
	}, nil
}

// Logout ends the session of this browser (P-17, P-19).
func (s *Server) Logout(ctx context.Context, _ apigen.LogoutRequestObject) (apigen.LogoutResponseObject, error) {
	session, ok := auth.SessionFromContext(ctx)
	if !ok {
		// The session middleware answers this case; the check keeps the handler
		// honest when a future route reaches it without one.
		return nil, ErrUnauthorized
	}

	if err := s.auth.DeleteSession(ctx, session.ID); err != nil {
		return nil, s.internalError(ctx, err)
	}

	return apigen.Logout204Response{
		Headers: apigen.Logout204ResponseHeaders{SetCookie: s.clearCookie(ctx).String()},
	}, nil
}

// LogoutAll ends every session of the Instance: Settings «Выйти на всех
// устройствах» (P-17, P-18).
func (s *Server) LogoutAll(ctx context.Context, _ apigen.LogoutAllRequestObject) (apigen.LogoutAllResponseObject, error) {
	if err := s.auth.DeleteAll(ctx); err != nil {
		return nil, s.internalError(ctx, err)
	}

	return apigen.LogoutAll204Response{
		Headers: apigen.LogoutAll204ResponseHeaders{SetCookie: s.clearCookie(ctx).String()},
	}, nil
}

// GetSession proves that the request carries a valid session; the SPA layout
// route of 008 calls it (P-17).
func (s *Server) GetSession(_ context.Context, _ apigen.GetSessionRequestObject) (apigen.GetSessionResponseObject, error) {
	return apigen.GetSession200JSONResponse{Authenticated: true}, nil
}

// clearCookie is the cookie that deletes the session cookie of this browser.
func (s *Server) clearCookie(ctx context.Context) *http.Cookie {
	return s.auth.ClearCookie(security.ClientFromContext(ctx).HTTPS)
}

// internalError logs err and answers 500 internal without its details: a
// database message never reaches a client (A-7, A-8).
func (s *Server) internalError(ctx context.Context, err error) *Error {
	slog.ErrorContext(ctx, "auth failed", "err", err)

	return NewError(http.StatusInternalServerError, apigen.ErrorCodeInternal)
}
