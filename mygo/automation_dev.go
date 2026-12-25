//go:build automation

package main

// Dev builds tagged "automation" (go build -tags automation) can be driven
// by mygo-automation; release builds leave the plugin out.
import _ "github.com/egoist/mygo/plugins/automation"
