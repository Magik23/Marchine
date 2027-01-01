//go:build !marchine_no_catver

package mame

import _ "embed"

//go:embed metadata/catver.ini
var bundledCatVer []byte
