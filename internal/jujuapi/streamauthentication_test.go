// Copyright 2026 Canonical.

package jujuapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	qt "github.com/frankban/quicktest"
	"go.uber.org/mock/gomock"

	"github.com/canonical/jimm/v3/internal/auth"
	"github.com/canonical/jimm/v3/internal/dbmodel"
	"github.com/canonical/jimm/v3/internal/errors"
	"github.com/canonical/jimm/v3/internal/middleware"
	"github.com/canonical/jimm/v3/internal/openfga"
)

func TestAuthenticateStream(t *testing.T) {
	newUser := func(name string, groups []string) *openfga.User {
		user := openfga.NewUser(&dbmodel.Identity{Name: name}, nil)
		user.SetIDPGroups(groups)
		return user
	}

	sessionUser := newUser("user@example.com", []string{"engineering"})
	serviceAccountUser := newUser("service@serviceaccount", []string{"platform"})
	browserUser := newUser("browser@example.com", []string{"web"})

	tests := []struct {
		name          string
		username      string
		password      string
		setBasicAuth  bool
		setCookie     bool
		setupMock     func(*MockStreamLoginManager)
		expectedUser  *openfga.User
		expectedError string
	}{
		{
			name:      "browser session cookie",
			setCookie: true,
			setupMock: func(mockLoginManager *MockStreamLoginManager) {
				mockLoginManager.EXPECT().AuthenticateBrowserSession(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
					func(ctx context.Context, w http.ResponseWriter, req *http.Request) (context.Context, error) {
						ctx = auth.ContextWithSessionIdentity(ctx, "browser@example.com")
						ctx = auth.ContextWithSessionGroups(ctx, []string{"web"})
						return ctx, nil
					},
				)
				mockLoginManager.EXPECT().LoginWithSessionCookie(gomock.Any(), "browser@example.com").Return(browserUser, nil)
			},
			expectedUser: browserUser,
		},
		{
			name:      "browser session cookie authentication fails",
			setCookie: true,
			setupMock: func(mockLoginManager *MockStreamLoginManager) {
				mockLoginManager.EXPECT().AuthenticateBrowserSession(gomock.Any(), gomock.Any(), gomock.Any()).Return(
					context.Background(), errors.New("expired session"),
				)
			},
			expectedError: "expired session",
		},
		{
			name:      "browser session cookie login fails",
			setCookie: true,
			setupMock: func(mockLoginManager *MockStreamLoginManager) {
				mockLoginManager.EXPECT().AuthenticateBrowserSession(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
					func(ctx context.Context, w http.ResponseWriter, req *http.Request) (context.Context, error) {
						return auth.ContextWithSessionIdentity(ctx, "browser@example.com"), nil
					},
				)
				mockLoginManager.EXPECT().LoginWithSessionCookie(gomock.Any(), "browser@example.com").Return(nil, errors.New("cookie login failed"))
			},
			expectedError: "cookie login failed",
		},
		{
			name:         "session token",
			password:     "session-token",
			setBasicAuth: true,
			setupMock: func(mockLoginManager *MockStreamLoginManager) {
				mockLoginManager.EXPECT().LoginWithSessionToken(gomock.Any(), "session-token").Return(sessionUser, nil)
			},
			expectedUser: sessionUser,
		},
		{
			name:         "client credentials",
			username:     "service",
			password:     "client-secret",
			setBasicAuth: true,
			setupMock: func(mockLoginManager *MockStreamLoginManager) {
				mockLoginManager.EXPECT().LoginClientCredentials(gomock.Any(), "service", "client-secret").Return(serviceAccountUser, nil)
			},
			expectedUser: serviceAccountUser,
		},
		{
			name:          "missing authentication",
			expectedError: "authentication missing",
		},
		{
			name:         "invalid client credentials",
			username:     "service",
			password:     "invalid",
			setBasicAuth: true,
			setupMock: func(mockLoginManager *MockStreamLoginManager) {
				mockLoginManager.EXPECT().LoginClientCredentials(gomock.Any(), "service", "invalid").Return(nil, errors.New("invalid client credentials"))
			},
			expectedError: "invalid client credentials",
		},
		{
			name:          "no basic auth header",
			setBasicAuth:  false,
			expectedError: "authentication missing",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			c := qt.New(t)
			ctrl := gomock.NewController(t)
			loginManager := NewMockStreamLoginManager(ctrl)
			if test.setupMock != nil {
				test.setupMock(loginManager)
			}
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if test.setCookie {
				req.AddCookie(&http.Cookie{
					Name:     auth.SessionName,
					Value:    "session-cookie",
					Secure:   true,
					HttpOnly: true,
					SameSite: http.SameSiteLaxMode,
				})
			}
			if test.setBasicAuth {
				req.SetBasicAuth(test.username, test.password)
			}
			rec := httptest.NewRecorder()

			ctx, err := authenticateStream(context.Background(), rec, req, loginManager)
			if test.expectedError != "" {
				c.Assert(err, qt.ErrorMatches, test.expectedError)
				c.Assert(errors.ErrorCode(err), qt.Equals, errors.CodeUnauthorized)
				return
			}

			c.Assert(err, qt.IsNil)
			user, err := middleware.IdentityFromContext(ctx)
			c.Assert(err, qt.IsNil)
			c.Assert(user, qt.Equals, test.expectedUser)
			c.Assert(user.IDPGroupIDs, qt.DeepEquals, test.expectedUser.IDPGroupIDs)
		})
	}
}
