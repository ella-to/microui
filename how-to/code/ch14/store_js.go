package main

import (
	"fmt"
	"syscall/js"
)

// A browser has no files, but it has localStorage.

const key = "habits"

// storage returns localStorage. Some browsers don't allow it and throw an
// exception. Go can only recover from that if it happens in a Call.
func storage() js.Value {
	return js.Global().Get("Reflect").Call("get", js.Global(), "localStorage")
}

func read() (data []byte, err error) {
	defer refused(&err)
	v := storage().Call("getItem", key)
	if v.IsNull() {
		return nil, nil
	}
	return []byte(v.String()), nil
}

func write(data []byte) (err error) {
	defer refused(&err)
	storage().Call("setItem", key, string(data))
	return nil
}

// refused turns a panic into an error.
func refused(err *error) {
	if e := recover(); e != nil {
		*err = fmt.Errorf("localStorage: %v", e)
	}
}
