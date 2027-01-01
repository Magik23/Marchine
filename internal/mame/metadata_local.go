//go:build marchine_no_catver

package mame

// Local-only builds do not embed any third-party CatVer classifications.
// Explicit or autodetected local metadata remains optional.
var bundledCatVer []byte
