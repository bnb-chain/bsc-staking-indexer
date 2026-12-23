package rpcerr

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/rpc"
)

type testRPCError struct{ error }

func (testRPCError) ErrorCode() int { return -32000 }

func TestSafe(t *testing.T) {
	const marker = "test-credential"
	for _, tc := range []struct {
		err  error
		want string
	}{
		{&url.Error{URL: "https://example.invalid/" + marker, Err: errors.New(marker)}, "RPC request failed"},
		{rpc.HTTPError{StatusCode: 401, Body: []byte(marker)}, "401"},
		{testRPCError{errors.New(marker)}, "-32000"},
	} {
		got := Safe(fmt.Errorf("request: %w", tc.err)).Error()
		if strings.Contains(got, marker) || !strings.Contains(got, tc.want) {
			t.Errorf("unexpected sanitized error for %T", tc.err)
		}
	}
	other := errors.New("block not found")
	if Safe(nil) != nil || Safe(other) != other {
		t.Fatal("unexpected change to a non-RPC error")
	}
}
