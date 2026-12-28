package main

import (
	"fmt"
	"syscall/js"
)

// A browser has no files, but it remembers strings.

const key = "tinywins"

// storage returns localStorage. Some browsers refuse it, in private windows for
// instance, by throwing. Go makes a panic of that, which can be recovered from,
// but only if it happens in a Call: hence this detour.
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

// refused makes an error of a panic.
func refused(err *error) {
	if e := recover(); e != nil {
		*err = fmt.Errorf("localStorage: %v", e)
	}
}
