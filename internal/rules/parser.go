package rules

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Preset describes a reusable portal rule shortcut.
type Preset struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Rule        string `json:"rule"`
	Description string `json:"description"`
}

// RuleSpec holds parsed target image requirements.
type RuleSpec struct {
	RawInput    string  `json:"rawInput"`
	PresetName  string  `json:"presetName,omitempty"`
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	MinKB       float64 `json:"minKB"`
	MaxKB       float64 `json:"maxKB"`
	Format      string  `json:"format"`
	FitMode     string  `json:"fitMode"`     // "cover" (default) or "contain"
	UpscaleMode string  `json:"upscaleMode"` // "auto" (default), "always", "off"
	Summary     string  `json:"summary"`
}

// CheckItem represents a single rule verification outcome.
type CheckItem struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Detail string `json:"detail"`
	Passed bool   `json:"passed"`
}

var builtinPresets = []Preset{
	{
		ID:          "passport",
		Label:       "Govt Photo",
		Rule:        "200x230 20-50kb jpg",
		Description: "200x230 px, 20 to 50 KB, JPG",
	},
	{
		ID:          "signature",
		Label:       "Signature",
		Rule:        "140x60 10-20kb jpg",
		Description: "140x60 px, 10 to 20 KB, JPG",
	},
	{
		ID:          "us-passport",
		Label:       "US Passport",
		Rule:        "600x600 50-240kb jpg",
		Description: "600x600 px, 50 to 240 KB, JPG",
	},
	{
		ID:          "upsc",
		Label:       "Exam Square",
		Rule:        "350x350 20-300kb jpg",
		Description: "350x350 px, 20 to 300 KB, JPG",
	},
	{
		ID:          "avatar",
		Label:       "Web Avatar",
		Rule:        "512x512 <=200kb webp",
		Description: "512x512 px, max 200 KB, WebP",
	},
	{
		ID:          "a4-id",
		Label:       "A4 ID Sheet",
		Rule:        "1240x1754 <=300kb jpg",
		Description: "A4 portrait sheet (1240x1754), max 300 KB, JPG",
	},
}

var (
	reDimSep = regexp.MustCompile(`(?i)\b(\d{2,5})(?:\s*px)?\s*(?:x|\*|by)\s*(\d{2,5})(?:\s*px)?\b`)
	reWidth  = regexp.MustCompile(`(?i)\bw\s*[:=]?\s*(\d{2,5})(?:\s*px)?\b`)
	reHeight = regexp.MustCompile(`(?i)\bh\s*[:=]?\s*(\d{2,5})(?:\s*px)?\b`)
	reRange    = regexp.MustCompile(`(?i)(?:between\s+)?(\d+(?:\.\d+)?)\s*(kb|mb|k|m)?\s*(?:-|to|and)\s*(\d+(?:\.\d+)?)\s*(kb|mb|k|m)\b`)
	reMinSize  = regexp.MustCompile(`(?i)(?:>=|>|min\s*)\s*(\d+(?:\.\d+)?)\s*(kb|mb|k|m)\b`)
	reMaxSize  = regexp.MustCompile(`(?i)(?:<=|<|max\s*|under\s*)?\s*(\d+(?:\.\d+)?)\s*(kb|mb|k|m)\b`)
	reFormat   = regexp.MustCompile(`(?i)\b(jpe?g|png|webp)\b`)
)

// Presets returns the built-in portal rule presets.
func Presets() []Preset {
	out := make([]Preset, len(builtinPresets))
	copy(out, builtinPresets)
	return out
}

// Parse interprets a one-line user rule string or preset name into a RuleSpec.
func Parse(input string) (RuleSpec, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return RuleSpec{}, fmt.Errorf("enter rules like \"200x230 20-50kb jpg\" or \"passport\"")
	}

	spec := RuleSpec{
		RawInput:    trimmed,
		FitMode:     "cover",
		UpscaleMode: "auto",
	}

	working := expandPreset(trimmed, &spec)
	extractDimensions(working, &spec)
	extractSizeBounds(working, &spec)
	extractFormatAndFlags(working, &spec)

	if spec.Width == 0 && spec.Height == 0 && spec.MaxKB == 0 && spec.MinKB == 0 && spec.Format == "" {
		return RuleSpec{}, fmt.Errorf("could not understand %q (try e.g. \"200x230 20-50kb jpg\")", trimmed)
	}

	if spec.Format == "" {
		if spec.MaxKB > 0 || spec.MinKB > 0 {
			spec.Format = "jpg"
		} else {
			spec.Format = "png"
		}
	}

	if spec.MinKB > 0 && spec.MaxKB > 0 && spec.MinKB > spec.MaxKB {
		spec.MinKB, spec.MaxKB = spec.MaxKB, spec.MinKB
	}

	spec.Summary = buildSummary(spec)
	return spec, nil
}

func expandPreset(input string, spec *RuleSpec) string {
	lower := strings.ToLower(strings.TrimSpace(input))
	aliases := map[string]string{
		"govt":       "passport",
		"govt photo": "passport",
		"pan":        "passport",
		"sign":       "signature",
		"visa":       "us-passport",
		"us":         "us-passport",
		"a4":         "a4-id",
		"aadhaar":    "a4-id",
		"adhar":      "a4-id",
	}
	if canonical, ok := aliases[lower]; ok {
		lower = canonical
	}
	for _, p := range builtinPresets {
		if lower == p.ID || lower == strings.ToLower(p.Label) {
			spec.PresetName = p.Label
			return p.Rule
		}
	}
	return input
}

func extractDimensions(input string, spec *RuleSpec) {
	if m := reDimSep.FindStringSubmatch(input); len(m) == 3 {
		spec.Width, _ = strconv.Atoi(m[1])
		spec.Height, _ = strconv.Atoi(m[2])
		return
	}
	if m := reWidth.FindStringSubmatch(input); len(m) == 2 {
		spec.Width, _ = strconv.Atoi(m[1])
	}
	if m := reHeight.FindStringSubmatch(input); len(m) == 2 {
		spec.Height, _ = strconv.Atoi(m[1])
	}
	if spec.Width == 0 && spec.Height == 0 && strings.Contains(strings.ToLower(input), "a4") {
		spec.Width, spec.Height = 1240, 1754
	}
}

func extractSizeBounds(input string, spec *RuleSpec) {
	cleaned := input
	if loc := reRange.FindStringSubmatchIndex(cleaned); loc != nil {
		m := reRange.FindStringSubmatch(cleaned)
		unitHi := normalizeUnit(m[4])
		unitLo := normalizeUnit(m[2])
		if unitLo == "" {
			unitLo = unitHi
		}
		spec.MinKB = toKB(m[1], unitLo)
		spec.MaxKB = toKB(m[3], unitHi)
		cleaned = cleaned[:loc[0]] + " " + cleaned[loc[1]:]
	}

	if loc := reMinSize.FindStringSubmatchIndex(cleaned); loc != nil {
		m := reMinSize.FindStringSubmatch(cleaned)
		spec.MinKB = toKB(m[1], normalizeUnit(m[2]))
		cleaned = cleaned[:loc[0]] + " " + cleaned[loc[1]:]
	}

	if m := reMaxSize.FindStringSubmatch(cleaned); len(m) == 3 {
		spec.MaxKB = toKB(m[1], normalizeUnit(m[2]))
	}
}

func extractFormatAndFlags(input string, spec *RuleSpec) {
	if m := reFormat.FindStringSubmatch(input); len(m) == 2 {
		fmtStr := strings.ToLower(m[1])
		if fmtStr == "jpeg" {
			fmtStr = "jpg"
		}
		spec.Format = fmtStr
	}

	lower := strings.ToLower(input)
	switch {
	case strings.Contains(lower, "contain") || strings.Contains(lower, "fit"):
		spec.FitMode = "contain"
	case strings.Contains(lower, "cover") || strings.Contains(lower, "crop"):
		spec.FitMode = "cover"
	}

	switch {
	case strings.Contains(lower, "no-upscale") || strings.Contains(lower, "fast"):
		spec.UpscaleMode = "off"
	case strings.Contains(lower, "always-upscale") || strings.Contains(lower, "upscale") || strings.Contains(lower, "hd"):
		spec.UpscaleMode = "always"
	}
}

func normalizeUnit(u string) string {
	switch strings.ToLower(strings.TrimSpace(u)) {
	case "m", "mb":
		return "mb"
	case "k", "kb":
		return "kb"
	default:
		return ""
	}
}

func toKB(numStr string, unit string) float64 {
	v, err := strconv.ParseFloat(numStr, 64)
	if err != nil {
		return 0
	}
	if unit == "mb" {
		return v * 1024
	}
	return v
}

func buildSummary(spec RuleSpec) string {
	var parts []string
	if spec.Width > 0 && spec.Height > 0 {
		parts = append(parts, fmt.Sprintf("%dx%d px", spec.Width, spec.Height))
	} else if spec.Width > 0 {
		parts = append(parts, fmt.Sprintf("%d px wide", spec.Width))
	} else if spec.Height > 0 {
		parts = append(parts, fmt.Sprintf("%d px tall", spec.Height))
	}

	switch {
	case spec.MinKB > 0 && spec.MaxKB > 0:
		parts = append(parts, fmt.Sprintf("%g-%g KB", spec.MinKB, spec.MaxKB))
	case spec.MaxKB > 0:
		parts = append(parts, fmt.Sprintf("<= %g KB", spec.MaxKB))
	case spec.MinKB > 0:
		parts = append(parts, fmt.Sprintf(">= %g KB", spec.MinKB))
	}

	if spec.Format != "" {
		parts = append(parts, strings.ToUpper(spec.Format))
	}
	return strings.Join(parts, " | ")
}

// Verify checks processed image metrics against the parsed RuleSpec.
func Verify(spec RuleSpec, width int, height int, sizeBytes int, format string) []CheckItem {
	var checks []CheckItem

	if spec.Width > 0 || spec.Height > 0 {
		dimOK := (spec.Width == 0 || width == spec.Width) && (spec.Height == 0 || height == spec.Height)
		label := fmt.Sprintf("%dx%d ok", width, height)
		if !dimOK {
			label = fmt.Sprintf("%dx%d mismatch", width, height)
		}
		detail := fmt.Sprintf("Target %dx%d", spec.Width, spec.Height)
		if spec.Width == 0 || spec.Height == 0 {
			detail = fmt.Sprintf("Actual %dx%d", width, height)
		}
		checks = append(checks, CheckItem{
			Key:    "dimensions",
			Label:  label,
			Detail: detail,
			Passed: dimOK,
		})
	} else {
		checks = append(checks, CheckItem{
			Key:    "dimensions",
			Label:  fmt.Sprintf("%dx%d ok", width, height),
			Detail: "Original aspect kept",
			Passed: true,
		})
	}

	actualKB := float64(sizeBytes) / 1024.0
	sizeOK := true
	if spec.MinKB > 0 && actualKB < spec.MinKB {
		sizeOK = false
	}
	if spec.MaxKB > 0 && actualKB > spec.MaxKB {
		sizeOK = false
	}

	sizeLabel := fmt.Sprintf("%.1f KB ok", actualKB)
	if !sizeOK {
		sizeLabel = fmt.Sprintf("%.1f KB out of range", actualKB)
	}
	sizeDetail := "No size limit"
	switch {
	case spec.MinKB > 0 && spec.MaxKB > 0:
		sizeDetail = fmt.Sprintf("Allowed %g to %g KB", spec.MinKB, spec.MaxKB)
	case spec.MaxKB > 0:
		sizeDetail = fmt.Sprintf("Max %g KB", spec.MaxKB)
	case spec.MinKB > 0:
		sizeDetail = fmt.Sprintf("Min %g KB", spec.MinKB)
	}
	checks = append(checks, CheckItem{
		Key:    "size",
		Label:  sizeLabel,
		Detail: sizeDetail,
		Passed: sizeOK,
	})

	fmtOK := spec.Format == "" || strings.EqualFold(spec.Format, format)
	fmtLabel := fmt.Sprintf("%s ok", strings.ToUpper(format))
	if !fmtOK {
		fmtLabel = fmt.Sprintf("%s expected %s", strings.ToUpper(format), strings.ToUpper(spec.Format))
	}
	checks = append(checks, CheckItem{
		Key:    "format",
		Label:  fmtLabel,
		Detail: "Output format verified",
		Passed: fmtOK,
	})

	return checks
}
