package rpcerr

import (
	"errors"
	"fmt"
	"net/url"

	"github.com/ethereum/go-ethereum/rpc"
)

// Safe strips credentials from request URLs, response bodies and RPC error messages.
func Safe(err error) error {
	var requestErr *url.Error
	if errors.As(err, &requestErr) {
		return fmt.Errorf("RPC request failed (%T)", requestErr.Err)
	}
	var responseErr rpc.HTTPError
	if errors.As(err, &responseErr) {
		return fmt.Errorf("RPC request failed (HTTP %d)", responseErr.StatusCode)
	}
	var rpcErr rpc.Error
	if errors.As(err, &rpcErr) {
		return fmt.Errorf("RPC request failed (code %d)", rpcErr.ErrorCode())
	}
	return err
}
