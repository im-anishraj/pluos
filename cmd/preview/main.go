// Run from the repository root after node playground/build.mjs.
package main

import (
	"log"
	"mime"
	"net/http"
)

func main() {
	_ = mime.AddExtensionType(".wasm", "application/wasm")
	_ = mime.AddExtensionType(".js", "text/javascript")
	log.Println("Preview at http://127.0.0.1:8765")
	log.Fatal(http.ListenAndServe("127.0.0.1:8765", http.FileServer(http.Dir("playground/dist/native"))))
}
