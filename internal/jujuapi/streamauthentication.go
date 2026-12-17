// Copyright 2026 Canonical.

package jujuapi

import (
	"context"
	stderrors "errors"
	"net/http"

	"github.com/juju/zaputil/zapctx"
	"go.uber.org/zap"

	"github.com/canonical/jimm/v3/internal/auth"
	"github.com/canonical/jimm/v3/internal/errors"
	"github.com/canonical/jimm/v3/internal/middleware"
	"github.com/canonical/jimm/v3/internal/openfga"
)

// streamLoginManager authenticates identities used to access streamed Juju
// endpoints.
type streamLoginManager interface {
	AuthenticateBrowserSession(ctx context.Context, w http.ResponseWriter, req *http.Request) (context.Context, error)
	LoginWithSessionCookie(ctx context.Context, identityID string) (*openfga.User, error)
	LoginClientCredentials(ctx context.Context, clientID string, clientSecret string) (*openfga.User, error)
	LoginWithSessionToken(ctx context.Context, sessionToken string) (*openfga.User, error)
}

// authenticateStream authenticates requests to streamed Juju endpoints.
// It supports browser session cookies as well as the Basic authentication
// schemes supported by Juju clients (an empty username indicates a JIMM session
// token; a non-empty username and password are client credentials).
func authenticateStream(ctx context.Context, w http.ResponseWriter, req *http.Request, loginManager streamLoginManager) (context.Context, error) {
	if _, err := req.Cookie(auth.SessionName); err == nil {
		ctx, err = loginManager.AuthenticateBrowserSession(ctx, w, req)
		if err != nil {
			return ctx, errors.Codef(errors.CodeUnauthorized, "%w", err)
		}
		user, err := loginManager.LoginWithSessionCookie(ctx, auth.SessionIdentityFromContext(ctx))
		if err != nil {
			return ctx, errors.Codef(errors.CodeUnauthorized, "%w", err)
		}
		return middleware.ContextWithIdentity(ctx, user), nil
	} else if !stderrors.Is(err, http.ErrNoCookie) {
		zapctx.Warn(ctx, "failed to read session cookie", zap.Error(err))
	}

	// Although the authentication details are sent via basic auth headers, they are not a username/password.
	// To understand why - the Juju client incorrectly used basic auth instead of bearer auth when sending
	// a session token. When performing a client-credential login, we incorrectly send the client id/secret
	// directly to JIMM instead of having the client exchange them for a token with the identity provider.
	//
	// We keep this behavior for backwards compatibility with the Juju client, but it is not a standard use of basic auth.
	username, password, ok := req.BasicAuth()
	if !ok {
		return ctx, errors.Codef(errors.CodeUnauthorized, "authentication missing")
	}

	var (
		user *openfga.User
		err  error
	)
	if username == "" {
		user, err = loginManager.LoginWithSessionToken(ctx, password)
	} else {
		user, err = loginManager.LoginClientCredentials(ctx, username, password)
	}
	if err != nil {
		return ctx, errors.Codef(errors.CodeUnauthorized, "%w", err)
	}

	return middleware.ContextWithIdentity(ctx, user), nil
}
