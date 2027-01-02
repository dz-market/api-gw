package interceptor

import (
	"context"
	"errors"
	"strings"
	"uuid"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	pjwt "github.com/dz-market/platform/security/jwt"
)

var (
	errInvalidAccessToken = status.Error(codes.Unauthenticated, "invalid access token")
	errServiceUnavailable = status.Error(codes.Unavailable, "service unavailable")
)

type TokenVerifier interface {
	Verify(ctx context.Context, token string) (pjwt.Claims, error)
}

func JWT(verifier TokenVerifier, methods []string) grpc.UnaryClientInterceptor {
	protected := make(map[string]struct{}, len(methods))
	for _, method := range methods {
		protected[method] = struct{}{}
	}

	return func(
		ctx context.Context, method string, req, reply any,
		conn *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption,
	) error {
		if _, ok := protected[method]; !ok {
			return invoker(ctx, method, req, reply, conn, opts...)
		}

		md, _ := metadata.FromOutgoingContext(ctx)

		token, ok := bearerToken(md)
		if !ok {
			return errInvalidAccessToken
		}

		claims, err := verifier.Verify(ctx, token)
		if err != nil {
			if errors.Is(err, pjwt.ErrPublicKeyUnavailable) {
				return errServiceUnavailable
			}

			return errInvalidAccessToken
		}

		userID, err := uuid.Parse(claims.Subject)
		if err != nil || userID == uuid.Nil() {
			return errInvalidAccessToken
		}

		md.Set("x-user-id", userID.String())
		ctx = metadata.NewOutgoingContext(ctx, md)

		return invoker(ctx, method, req, reply, conn, opts...)
	}
}

func bearerToken(md metadata.MD) (string, bool) {
	values := md.Get("authorization")
	if len(values) != 1 {
		return "", false
	}

	scheme, token, ok := strings.Cut(values[0], " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}

	token = strings.TrimLeft(token, " ")

	return token, token != ""
}
