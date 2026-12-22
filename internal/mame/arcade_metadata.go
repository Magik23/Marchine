package mame

import (
	"fmt"
	"strconv"
	"strings"
)

// Only retain concise, useful browsing metadata. Multi-screen machines are
// identified as such rather than presenting one screen as the whole machine.
func arcadeTechnicalMetadata(mx machineXML) (orientation, video, controls string) {
	for _, d := range mx.Displays {
		var o string
		switch d.Rotate {
		case "0", "180":
			o = "H"
		case "90", "270":
			o = "V"
		}
		if o != "" {
			if orientation == "" {
				orientation = o
			} else if orientation != o {
				orientation = "Mixed"
			}
		}
	}
	if len(mx.Displays) == 1 {
		d := mx.Displays[0]
		var parts []string
		if d.Width > 0 && d.Height > 0 {
			parts = append(parts, fmt.Sprintf("%d×%d", d.Width, d.Height))
		}
		if hz, err := strconv.ParseFloat(d.Refresh, 64); err == nil && hz > 0 && hz < 10000 {
			parts = append(parts, fmt.Sprintf("%.2f Hz", hz))
		}
		if d.Type != "" && (d.Type != "raster" || len(parts) == 0) {
			parts = append(parts, d.Type)
		}
		video = strings.Join(parts, " · ")
	} else if len(mx.Displays) > 1 {
		video = fmt.Sprintf("%d screens", len(mx.Displays))
	}
	var parts []string
	seen := map[string]bool{}
	for _, c := range mx.Input.Controls {
		kind := c.Type
		switch kind {
		case "only_buttons":
			if c.Buttons <= 0 {
				continue
			}
			kind = ""
		case "joy":
			kind = "Joystick"
			if c.Ways != "" {
				kind = c.Ways + "-way joystick"
			}
		case "doublejoy":
			kind = "Dual joystick"
		case "lightgun":
			kind = "Lightgun"
		case "trackball":
			kind = "Trackball"
		case "dial":
			kind = "Dial"
		case "paddle":
			kind = "Paddle"
		case "stick":
			kind = "Analog stick"
		case "":
			continue
		}
		if c.Buttons > 0 {
			if kind != "" {
				kind += " · "
			}
			kind += fmt.Sprintf("%d buttons", c.Buttons)
		}
		if !seen[kind] {
			parts = append(parts, kind)
			seen[kind] = true
		}
	}
	controls = strings.Join(parts, " / ")
	return
}
