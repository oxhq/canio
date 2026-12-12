package browser

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"testing"

	"github.com/gobwas/ws"
)

func TestRemoteStartupErrorOnlyExposesSafeDiagnostics(t *testing.T) {
	const privateDetail = "synthetic fixture detail"
	tests := []struct {
		name  string
		cause error
		want  string
	}{
		{name: "upgrade status", cause: ws.StatusError(403), want: "remote CDP WebSocket upgrade failed (HTTP 403)"},
		{name: "transport timeout", cause: &net.DNSError{IsTimeout: true}, want: "remote CDP connection timed out"},
		{name: "other dial failure", cause: errors.New(privateDetail), want: "could not connect to the remote CDP WebSocket"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := remoteStartupError(fmt.Errorf("could not dial %q: %w", privateDetail, test.cause))
			if got.Error() != test.want || strings.Contains(got.Error(), privateDetail) {
				t.Fatalf("expected safe diagnostic %q", test.want)
			}
		})
	}

	for _, cause := range []error{context.Canceled, context.DeadlineExceeded} {
		got := remoteStartupError(fmt.Errorf("%s: %w", privateDetail, cause))
		if !errors.Is(got, cause) || strings.Contains(got.Error(), privateDetail) {
			t.Fatal("expected a safe error that retains the context cause")
		}
	}
}
