// Copyright (C) 2026 Pierre Dionne
// SPDX-License-Identifier: GPL-3.0-only

package winhost

import (
	_ "embed"
	"encoding/json"
)

const (
	ProfileID            = "{dd917cae-17f9-51e1-bfa5-dd12d1abc0e1}"
	launchCols           = 124
	launchRows           = 48
	launchBudgetPercent  = 90
	restoreWidthPercent  = 80
	restoreHeightPercent = 95
)

// The installer reads this exact catalog too. Only Marchine's private host
// selects a matching default profile at launch; system Terminal is untouched.
//
//go:embed launch_profiles.json
var profileJSON []byte

type launchProfile struct {
	Font int    `json:"font"`
	ID   string `json:"id"`
}

var launchProfiles = func() []launchProfile {
	var p []launchProfile
	if err := json.Unmarshal(profileJSON, &p); err != nil || len(p) == 0 {
		panic("invalid embedded Marchine launch profiles")
	}
	return p
}()

type workArea struct {
	Left, Top, Right, Bottom int32
}

type launchPlan struct {
	Profile         launchProfile
	Width, Height   int
	Cols, Rows      int
	DPI             int
	WorkKnown, Fits bool
	Compact         bool
}

// Estimate conservatively using Cascadia Mono cell bounds, native title bar,
// padding and a little screen-edge clearance. The Terminal host determines
// exact rendered cell metrics; the geometry is not a permanent window lock.
func estimateWindow(font, dpi int) (width, height int) {
	ceil := func(n, d int) int { return (n + d - 1) / d }
	cellW := ceil(font*13*dpi, 15*96)
	cellH := ceil(font*5*dpi, 3*96)
	return launchCols*cellW + ceil(32*dpi, 96),
		launchRows*cellH + ceil(48*dpi, 96)
}

// Keep font selection independent of the larger restored grid.
func chooseLaunchPlan(work workArea, dpi int) launchPlan {
	p := chooseFontPlan(work, dpi)
	p.Cols, p.Rows = launchCols, launchRows
	if !p.Fits {
		return p
	}
	width, height := int(work.Right-work.Left), int(work.Bottom-work.Top)
	ceil := func(n, d int) int { return (n + d - 1) / d }
	cellW := ceil(p.Profile.Font*13*p.DPI, 15*96)
	cellH := ceil(p.Profile.Font*5*p.DPI, 3*96)
	padW, padH := ceil(32*p.DPI, 96), ceil(48*p.DPI, 96)
	margin := ceil(8*p.DPI, 96)
	budgetW := min(width*restoreWidthPercent/100, width-2*margin)
	budgetH := min(height*restoreHeightPercent/100, height-2*margin)
	p.Cols = max(launchCols, (budgetW-padW)/cellW)
	p.Rows = max(launchRows, (budgetH-padH)/cellH)
	p.Width, p.Height = p.Cols*cellW+padW, p.Rows*cellH+padH
	return p
}

func chooseFontPlan(work workArea, dpi int) launchPlan {
	if dpi < 48 || dpi > 768 {
		dpi = 96
	}
	p := launchPlan{Profile: launchProfiles[3], DPI: dpi}
	width, height := int(work.Right-work.Left), int(work.Bottom-work.Top)
	p.WorkKnown = width > 0 && height > 0
	if !p.WorkKnown {
		p.Width, p.Height = estimateWindow(p.Profile.Font, dpi)
		return p
	}
	// Target about 90% of both usable screen dimensions for the initial
	// restored window. Prefer at least ~9 physical font pixels. If that
	// cannot fit the compact budget, prioritize a readable, fully fitted
	// window over a cramped/tiny font on a low-resolution laptop.
	margin := (8*dpi + 95) / 96
	compactW, compactH := width*launchBudgetPercent/100, height*launchBudgetPercent/100
	for _, profile := range launchProfiles {
		w, h := estimateWindow(profile.Font, dpi)
		if profile.Font*4*dpi >= 9*3*96 && w <= compactW && h <= compactH {
			p.Profile, p.Width, p.Height = profile, w, h
			p.Fits, p.Compact = true, true
			return p
		}
	}
	// On a smaller display choose the smallest readable fitted tier first,
	// then progressively smaller tiers if DPI/available workspace requires.
	for i := len(launchProfiles) - 1; i >= 0; i-- {
		profile := launchProfiles[i]
		w, h := estimateWindow(profile.Font, dpi)
		if profile.Font*4*dpi >= 9*3*96 && w+2*margin <= width && h+2*margin <= height {
			p.Profile, p.Width, p.Height = profile, w, h
			p.Fits = true
			return p
		}
	}
	for _, profile := range launchProfiles {
		p.Profile = profile
		p.Width, p.Height = estimateWindow(profile.Font, dpi)
		p.Fits = p.Width+2*margin <= width && p.Height+2*margin <= height
		if p.Fits {
			break
		}
	}
	// Extremely constrained work areas still use the smallest supported font.
	// Native fullscreen maximizes initial space; normal window fit remains
	// best-effort without dropping the original 124x48 grid.

	return p
}
