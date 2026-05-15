package recovery_test

import (
	"fmt"
	"os"
	"os/exec"
	"testing"

	"github.com/pubgo/funk/assert"
	"github.com/pubgo/funk/generic"
	"github.com/pubgo/funk/log"
	"github.com/pubgo/funk/recovery"
	"github.com/pubgo/funk/result"
)

func testExit1() {
	testExit()
}

func testExit() {
	defer recovery.Exit()

	assert.Must(fmt.Errorf("test"))
}

func TestExit(t *testing.T) {
	if os.Getenv("TEST_RECOVERY_EXIT") == "1" {
		testExit1()
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestExit$")
	cmd.Env = append(os.Environ(), "TEST_RECOVERY_EXIT=1")
	err := cmd.Run()
	if exitErr, ok := err.(*exec.ExitError); ok && !exitErr.Success() {
		return
	}
	t.Fatalf("expected recovery.Exit to terminate with a non-zero status, got %v", err)
}

func TestErr(t *testing.T) {
	handler := func() (gErr error) {
		defer recovery.Err(&gErr)

		panic("ok")
	}

	err := handler()
	if generic.IsNil(err) {
		t.Log(err)
	}
}

func TestResult(t *testing.T) {
	type A struct {
		A string
		B string
	}

	handler := func() (r result.Result[A]) {
		defer recovery.Err(&r.E)

		r = r.WithVal(A{A: "hello"})
		panic("ok")
	}

	t.Log(handler())
	t.Log(handler().OrElse(A{A: "error"}).A)
}

func TestName(t *testing.T) {
	defer recovery.DebugPrint()

	log.Print("test panic")
	hello()
}

func hello() {
	panic("hello")
}

func TestTesting(t *testing.T) {
	if os.Getenv("TEST_RECOVERY_TESTING") == "1" {
		defer recovery.Testing(t)

		log.Print("test panic")
		hello()
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestTesting$")
	cmd.Env = append(os.Environ(), "TEST_RECOVERY_TESTING=1")
	err := cmd.Run()
	if exitErr, ok := err.(*exec.ExitError); ok && !exitErr.Success() {
		return
	}
	t.Fatalf("expected recovery.Testing to fail the subprocess test, got %v", err)
}
