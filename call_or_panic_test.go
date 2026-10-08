package function

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func assertPanicsWithErrorMessage(t *testing.T, fn func(), expectMessage string) {
	t.Helper()

	defer func() {
		recovered := recover()
		assert.NotNil(t, recovered)

		err, ok := recovered.(error)
		assert.True(t, ok)

		assert.Equal(t, expectMessage, err.Error())

	}()

	fn()
}

func TestCallOrPanic(t *testing.T) {
	tests := []struct {
		name          string
		fn            func() (int, error)
		expect        int
		expectPanic   bool
		expectMessage string
	}{
		{
			name: "success",
			fn: func() (int, error) {
				return 42, nil
			},
			expect: 42,
		},
		{
			name: "panics",
			fn: func() (int, error) {
				return 0, errors.New("error")
			},
			expectPanic:   true,
			expectMessage: "error",
		},
	}

	for _, tc := range tests {

		t.Run(tc.name, func(t *testing.T) {

			if tc.expectPanic {

				assertPanicsWithErrorMessage(t, func() {
					_ = CallOrPanic(tc.fn)
				}, tc.expectMessage)
				return
			}

			result := CallOrPanic(tc.fn)
			assert.Equal(t, tc.expect, result)

		})
	}
}

func TestCallOrPanic1(t *testing.T) {

	tests := []struct {
		name        string
		arg         int
		fn          func(int) (string, error)
		expect      string
		expectPanic bool
		expectMsg   string
	}{
		{
			name: "success",
			arg:  7,
			fn: func(arg int) (string, error) {
				return "data", nil
			},
			expect: "data",
		},
		{
			name: "panics",
			arg:  9,
			fn: func(arg int) (string, error) {
				return "", errors.New("error")
			},
			expectPanic: true,
			expectMsg:   "error",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {

			if tc.expectPanic {

				assertPanicsWithErrorMessage(t, func() {
					_ = CallOrPanic1(tc.fn, tc.arg)
				}, tc.expectMsg)
				return
			}

			result := CallOrPanic1(tc.fn, tc.arg)
			assert.Equal(t, tc.expect, result)

		})
	}
}

func TestCallOrPanic2(t *testing.T) {

	tests := []struct {
		name          string
		arg1          int
		arg2          int
		fn            func(int, int) (int, error)
		expect        int
		expectPanic   bool
		expectMessage string
	}{
		{
			name: "success",
			arg1: 1,
			arg2: 2,
			fn: func(arg1 int, arg2 int) (int, error) {
				return arg1 + arg2, nil
			},
			expect: 3,
		},
		{
			name: "panics",
			arg1: 0,
			arg2: 0,
			fn: func(int, int) (int, error) {
				return 0, errors.New("error")
			},
			expectPanic:   true,
			expectMessage: "error",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {

			if tc.expectPanic {
				assertPanicsWithErrorMessage(t, func() {

					_ = CallOrPanic2(tc.fn, tc.arg1, tc.arg2)
				}, tc.expectMessage)

				return
			}

			result := CallOrPanic2(tc.fn, tc.arg1, tc.arg2)
			assert.Equal(t, tc.expect, result)

		})
	}
}

func TestCallOrPanicArgs(t *testing.T) {
	tests := []struct {
		name          string
		args          []string
		fn            func(...string) (string, error)
		expect        string
		expectPanic   bool
		expectMessage string
	}{
		{
			name: "success",
			args: []string{"a", "b", "c"},
			fn: func(args ...string) (string, error) {
				return strings.Join(args, ":"), nil
			},
			expect: "a:b:c",
		},
		{
			name: "panics",
			args: []string{"x", "y"},
			fn: func(args ...string) (string, error) {
				return "", errors.New("error")
			},
			expectPanic:   true,
			expectMessage: "error",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {

			if tc.expectPanic {

				assertPanicsWithErrorMessage(t, func() {
					_ = CallOrPanicArgs(tc.fn, tc.args)
				}, tc.expectMessage)
				return
			}

			result := CallOrPanicArgs(tc.fn, tc.args)
			assert.Equal(t, tc.expect, result)

		})
	}
}
