package errors_test

import (
	"testing"

	"github.com/pubgo/funk/errors"
	"github.com/pubgo/funk/proto/testcodepb"
)

func TestErrCode(t *testing.T) {
	err1 := errors.Wrap(errors.NewCodeErr(testcodepb.TestErrCodeDbConn), "hello")
	rr := errors.Is(err1, errors.NewCodeErr(testcodepb.TestErrCodeDbConn))
	if !rr {
		t.Fatal("not match")
	}

	t.Log(errors.As(err1, testcodepb.TestErrCodeDbConn))
}

func TestNewCodeErrWithMsg(t *testing.T) {
	// the message is returned as written: ids and fingerprints are case sensitive
	for _, msg := range []string{
		"hello world",
		"remote ssh not supported for dev_id noSuchDev_ABCxyz, key SHA256:pN08",
	} {
		err1 := errors.NewCodeErrWithMsg(testcodepb.TestErrCodeDbConn, " "+msg+" ")
		var err2 *errors.ErrCode
		if !errors.As(err1, &err2) {
			t.Fatal("errors.As should have returned true")
		}
		if err2.Error() != msg {
			t.Fatalf("message not match: got %q, want %q", err2.Error(), msg)
		}
	}
}
