package winhost

import "testing"

func TestLaunchProfileCatalog(t *testing.T) {
	if len(launchProfiles) != 6 || launchProfiles[0].ID != ProfileID {
		t.Fatal("invalid default profile")
	}
	seen := map[string]bool{}
	for i, p := range launchProfiles {
		if p.Font != 10-i || p.ID == "" || seen[p.ID] {
			t.Fatalf("invalid tier: %+v", p)
		}
		seen[p.ID] = true
	}
}

func TestLaunchPlan(t *testing.T) {
	tests := []struct {
		name          string
		work          workArea
		dpi, wantFont int
		wantFit       bool
	}{
		{"large", workArea{0, 0, 2560, 1440}, 96, 10, true},
		{"desktop", workArea{0, 0, 1920, 1040}, 96, 10, true},
		{"desktop125", workArea{0, 0, 1920, 1030}, 120, 8, true},
		{"laptop1200p125", workArea{0, 0, 1920, 1150}, 120, 9, true},
		{"laptop", workArea{0, 0, 1366, 720}, 96, 7, true},
		{"laptop125", workArea{0, 0, 1366, 720}, 120, 6, true},
		{"laptop150", workArea{0, 0, 1366, 720}, 144, 5, true},
		{"desktop150", workArea{0, 0, 1920, 1140}, 144, 7, true},
		{"offset", workArea{30, 40, 1950, 1080}, 96, 10, true},
		{"tiny", workArea{0, 0, 640, 360}, 144, 5, false},
		{"unknown", workArea{}, 96, 7, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := chooseLaunchPlan(tt.work, tt.dpi)
			if p.Profile.Font != tt.wantFont || p.Fits != tt.wantFit {
				t.Fatalf("%+v", p)
			}
			if p.Compact && (p.Width > max(estimateMinimumWidth(p), int(tt.work.Right-tt.work.Left)*restoreWidthPercent/100) || p.Height > int(tt.work.Bottom-tt.work.Top)*restoreHeightPercent/100) {
				t.Fatalf("compact target exceeded: %+v", p)
			}
			if p.Cols < launchCols || p.Rows < launchRows {
				t.Fatal("minimum grid lost")
			}
			if p.Fits && (p.Width > int(tt.work.Right-tt.work.Left) || p.Height > int(tt.work.Bottom-tt.work.Top)) {
				t.Fatalf("does not fit: %+v", p)
			}
		})
	}
}

func TestExpandedRestoreGrid(t *testing.T) {
	p := chooseLaunchPlan(workArea{0, 0, 1920, 1040}, 96)
	if p.Profile.Font != 10 || p.Cols != 167 || p.Rows != 55 {
		t.Fatalf("%+v", p)
	}
	p = chooseLaunchPlan(workArea{0, 0, 1366, 720}, 96)
	if p.Profile.Font != 7 || p.Cols != 151 || p.Rows != 53 {
		t.Fatalf("%+v", p)
	}
	p = chooseLaunchPlan(workArea{}, 96)
	if p.Cols != launchCols || p.Rows != launchRows {
		t.Fatalf("%+v", p)
	}
}

func estimateMinimumWidth(p launchPlan) int {
	w, _ := estimateWindow(p.Profile.Font, p.DPI)
	return w
}
