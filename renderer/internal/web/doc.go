// Package web is the browser host: it shows a scene as DOM elements.
//
// host.js holds the views and applies batches; it is embedded in the wasm
// binary and started by New, so a page only has to load the program. Under a
// Content-Security-Policy that forbids that, serve host.js and load it with a
// <script> tag first.
package web
