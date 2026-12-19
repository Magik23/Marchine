package winhost

import "testing"

func TestLaunchProfileCatalog(t *testing.T) {
	if len(launchProfiles) != 5 || launchProfiles[0].ID != ProfileID {
		t.Fatal("invalid default profile")
	}
	seen := map[string]bool{}
	for i, p := range launchProfiles {
		if p.Font != 9-i || p.ID == "" || seen[p.ID] {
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
		{"desktop", workArea{0, 0, 1920, 1040}, 96, 8, true},
		{"desktop125", workArea{0, 0, 1920, 1030}, 120, 6, true},
		{"laptop1200p125", workArea{0, 0, 1920, 1150}, 120, 7, true},
		{"laptop", workArea{0, 0, 1366, 720}, 96, 7, true},
		{"laptop125", workArea{0, 0, 1366, 720}, 120, 6, true},
		{"laptop150", workArea{0, 0, 1366, 720}, 144, 5, true},
		{"desktop150", workArea{0, 0, 1920, 1140}, 144, 6, true},
		{"offset", workArea{30, 40, 1950, 1080}, 96, 8, true},
		{"tiny", workArea{0, 0, 640, 360}, 144, 5, false},
		{"unknown", workArea{}, 96, 7, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := chooseLaunchPlan(tt.work, tt.dpi)
			if p.Profile.Font != tt.wantFont || p.Fits != tt.wantFit {
				t.Fatalf("%+v", p)
			}
			if p.Compact && (p.Width > int(tt.work.Right-tt.work.Left)*70/100 || p.Height > int(tt.work.Bottom-tt.work.Top)*70/100) {
				t.Fatalf("compact target exceeded: %+v", p)
			}
			if p.Fits && (p.Width > int(tt.work.Right-tt.work.Left) || p.Height > int(tt.work.Bottom-tt.work.Top)) {
				t.Fatalf("does not fit: %+v", p)
			}
		})
	}
}
