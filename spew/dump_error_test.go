/*
 * Copyright (c) 2013-2016 Dave Collins <dave@davec.name>
 *
 * Permission to use, copy, modify, and distribute this software for any
 * purpose with or without fee is hereby granted, provided that the above
 * copyright notice and this permission notice appear in all copies.
 *
 * THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES
 * WITH REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF
 * MERCHANTABILITY AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR
 * ANY SPECIAL, DIRECT, INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES
 * WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN AN
 * ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION, ARISING OUT OF
 * OR IN CONNECTION WITH THE USE OR PERFORMANCE OF THIS SOFTWARE.
 */

package spew_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/davecgh/go-spew/spew"
)

// NestedErr wraps another error. Error has a pointer receiver.
type NestedErr struct {
	Err error
}

func (e *NestedErr) Error() string {
	return e.Err.Error()
}

// ErrWrap is dumped both as a value and as a pointer. Error has a pointer
// receiver, so the value is not addressable when passed to Dump.
type ErrWrap struct {
	NestedErr *NestedErr
}

func (e *ErrWrap) Error() string {
	return e.NestedErr.Error()
}

// TestDumpUnaddressablePointerError ensures dumping a non-pointer struct whose
// Error method has a pointer receiver does not fault, and that dumping a
// pointer to the same struct still prints the error string.
func TestDumpUnaddressablePointerError(t *testing.T) {
	err := ErrWrap{
		NestedErr: &NestedErr{
			Err: fmt.Errorf("this is an error"),
		},
	}

	got := spew.Sdump(err)
	if spew.UnsafeDisabled {
		if strings.Contains(got, "PANIC=") {
			t.Fatalf("Sdump(value) = %q", got)
		}
	} else if got != "(spew_test.ErrWrap) this is an error\n" {
		t.Fatalf("Sdump(value) = %q", got)
	}

	pgot := spew.Sdump(&err)
	if !strings.HasPrefix(pgot, "(*spew_test.ErrWrap)(") ||
		!strings.HasSuffix(pgot, "(this is an error)\n") ||
		strings.Contains(pgot, "NestedErr:") {
		t.Fatalf("Sdump(pointer) = %q", pgot)
	}
}
