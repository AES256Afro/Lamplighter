package server

import "net/http"

// lamplighterConsoleCSP is a second Content-Security-Policy on console
// documents; a browser enforces every policy it is sent. ARTEX's own policy
// (frame-ancestors) is left as it is.
//
// img-src: the console shows text shaped by targets and by the model. With no
// image policy, markup that reached the page could make the operator's browser
// fetch an attacker's URL and carry data out in it. The console's own images
// are same-origin files, data: URIs and blob: URLs.
//
// script-src is not set: the exported Next.js pages use inline scripts, which
// need hashes worked out at build time.
const lamplighterConsoleCSP = "img-src 'self' data: blob:; object-src 'none'; base-uri 'self'"

func lamplighterConsoleHeaders(h http.Header) {
	h.Add("Content-Security-Policy", lamplighterConsoleCSP)
}
