package mmunobin

import (
	"strings"
	"unicode"
)

var commonAcronyms = map[string]string{
	"ai":    "AI",
	"api":   "API",
	"gcp":   "GCP",
	"http":  "HTTP",
	"https": "HTTPS",
	"iam":   "IAM",
	"id":    "ID",
	"ip":    "IP",
	"json":  "JSON",
	"kms":   "KMS",
	"sql":   "SQL",
	"uri":   "URI",
	"url":   "URL",
}

func KebabName(name string) string {
	if name == "" {
		return ""
	}

	runes := []rune(strings.ReplaceAll(strings.ReplaceAll(name, "_", "-"), " ", "-"))
	words := make([]string, 0)
	current := make([]rune, 0, len(runes))
	flush := func() {
		if len(current) == 0 {
			return
		}
		words = append(words, string(current))
		current = current[:0]
	}

	for i, r := range runes {
		if r == '-' || r == '/' || r == '.' {
			flush()
			continue
		}

		if len(current) > 0 && unicode.IsUpper(r) {
			prev := runes[i-1]
			nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if unicode.IsLower(prev) || unicode.IsDigit(prev) || unicode.IsUpper(prev) && nextLower {
				flush()
			}
		}

		current = append(current, unicode.ToLower(r))
	}
	flush()

	return strings.Join(words, "-")
}

func PascalName(name string) string {
	if name == "" {
		return ""
	}

	parts := strings.Split(KebabName(name), "-")
	var builder strings.Builder
	for _, part := range parts {
		if part == "" {
			continue
		}
		if acronym, ok := commonAcronyms[part]; ok {
			builder.WriteString(acronym)
			continue
		}
		runes := []rune(part)
		builder.WriteRune(unicode.ToUpper(runes[0]))
		for _, r := range runes[1:] {
			builder.WriteRune(r)
		}
	}
	return builder.String()
}
