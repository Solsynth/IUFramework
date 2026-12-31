// Hello is the smallest IUF app: one window and one Go method called from
// the page.
//
//	go run ./examples/hello
package main

import (
	"log"
	"runtime"

	"src.solsynth.dev/islandui/iuf"
)

// Greeter is callable from the page. In a real project `iuf generate`
// writes a typed TypeScript client for it; this example uses the untyped
// window.iuf.call to stay in a single file.
type Greeter struct{}

// Greet returns a greeting.
func (Greeter) Greet(name string) string {
	return "Hello " + name + ", from Go " + runtime.Version() + "!"
}

const page = `<!doctype html>
<html>
<head>
  <title>Hello IUF</title>
  <style>
    :root { color-scheme: light dark; font-family: system-ui, sans-serif; }
    body { height: 100vh; margin: 0; display: grid; place-content: center; text-align: center; }
  </style>
</head>
<body>
  <h1>Hello IUF</h1>
  <p id="greeting">…</p>
  <script>
    iuf.call("Greeter.Greet", "world").then((text) => {
      document.getElementById("greeting").textContent = text;
    });
  </script>
</body>
</html>`

func main() {
	iuf.Bind(Greeter{})
	iuf.App.WhenReady(func() {
		win := iuf.NewWindow(iuf.WindowOptions{Width: 480, Height: 320})
		win.Page().LoadHTML(page, "")
	})
	if err := iuf.App.Run(); err != nil {
		log.Fatal(err)
	}
}
