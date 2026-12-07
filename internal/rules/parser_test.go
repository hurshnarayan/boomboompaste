package rules

import "testing"

func TestParseRules(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantW      int
		wantH      int
		wantMinKB  float64
		wantMaxKB  float64
		wantFormat string
		wantErr    bool
	}{
		{
			name:       "standard portal rule",
			input:      "200x230 20-50kb jpg",
			wantW:      200,
			wantH:      230,
			wantMinKB:  20,
			wantMaxKB:  50,
			wantFormat: "jpg",
		},
		{
			name:       "natural wording",
			input:      "200 by 230 between 20 and 50 kb jpeg",
			wantW:      200,
			wantH:      230,
			wantMinKB:  20,
			wantMaxKB:  50,
			wantFormat: "jpg",
		},
		{
			name:       "single max kb",
			input:      "140x60 50kb png",
			wantW:      140,
			wantH:      60,
			wantMinKB:  0,
			wantMaxKB:  50,
			wantFormat: "png",
		},
		{
			name:       "preset passport",
			input:      "passport",
			wantW:      200,
			wantH:      230,
			wantMinKB:  20,
			wantMaxKB:  50,
			wantFormat: "jpg",
		},
		{
			name:       "megabyte webp",
			input:      "512x512 <1.5mb webp",
			wantW:      512,
			wantH:      512,
			wantMinKB:  0,
			wantMaxKB:  1536,
			wantFormat: "webp",
		},
		{
			name:       "attached px suffix and mb",
			input:      "1200x1200px 2mb jpg",
			wantW:      1200,
			wantH:      1200,
			wantMinKB:  0,
			wantMaxKB:  2048,
			wantFormat: "jpg",
		},
		{
			name:       "spaced px suffixes",
			input:      "1200px x 800px <=1mb png",
			wantW:      1200,
			wantH:      800,
			wantMinKB:  0,
			wantMaxKB:  1024,
			wantFormat: "png",
		},
		{
			name:    "empty error",
			input:   "   ",
			wantErr: true,
		},
		{
			name:    "gibberish error",
			input:   "hello world",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Parse(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q, got %+v", tc.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.input, err)
			}
			if got.Width != tc.wantW || got.Height != tc.wantH {
				t.Errorf("dims = %dx%d, want %dx%d", got.Width, got.Height, tc.wantW, tc.wantH)
			}
			if got.MinKB != tc.wantMinKB || got.MaxKB != tc.wantMaxKB {
				t.Errorf("kb = %g-%g, want %g-%g", got.MinKB, got.MaxKB, tc.wantMinKB, tc.wantMaxKB)
			}
			if got.Format != tc.wantFormat {
				t.Errorf("format = %q, want %q", got.Format, tc.wantFormat)
			}
		})
	}
}

func TestVerify(t *testing.T) {
	spec, err := Parse("200x230 20-50kb jpg")
	if err != nil {
		t.Fatal(err)
	}
	checks := Verify(spec, 200, 230, 34816, "jpg")
	if len(checks) != 3 {
		t.Fatalf("expected 3 checks, got %d", len(checks))
	}
	for _, c := range checks {
		if !c.Passed {
			t.Errorf("expected check %q to pass, got detail %q", c.Key, c.Detail)
		}
	}

	badChecks := Verify(spec, 200, 230, 10240, "jpg")
	if badChecks[1].Passed {
		t.Errorf("expected size check to fail for 10 KB when min is 20 KB")
	}
}
