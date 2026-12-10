package main

import (
	"fmt"
	"net/http"
	"path/filepath"
)

const indexHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
  <title>{{xml .Name}}</title>
  <style>html, body { margin: 0; height: 100%; overflow: hidden; background: #101218; }</style>
</head>
<body>
  <script src="wasm_exec.js"></script>
  <script>
    const go = new Go();
    WebAssembly.instantiateStreaming(fetch("main.wasm"), go.importObject)
      .then(({ instance }) => go.run(instance))
      .catch((err) => { document.body.style.color = "#fff"; document.body.textContent = err; });
  </script>
</body>
</html>
`

func buildWeb(a *app) error {
	if err := execute([]string{"GOOS=js", "GOARCH=wasm"},
		"go", "build", "-ldflags=-s -w", "-o", filepath.Join(a.out, "main.wasm"), a.Pkg); err != nil {
		return err
	}
	root, err := output("go", "env", "GOROOT")
	if err != nil {
		return err
	}
	if err := copyFile(filepath.Join(a.out, "wasm_exec.js"), filepath.Join(root, "lib", "wasm", "wasm_exec.js")); err != nil {
		return err
	}
	fmt.Println("built", a.out)
	return writeTemplate(filepath.Join(a.out, "index.html"), indexHTML, a)
}

func runWeb(a *app) error {
	files := http.FileServer(http.Dir(a.out))
	fmt.Printf("serving http://%s\n", a.addr)
	return http.ListenAndServe(a.addr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store") // always the latest build
		files.ServeHTTP(w, r)
	}))
}
