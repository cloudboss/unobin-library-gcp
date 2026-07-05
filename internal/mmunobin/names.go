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
	return pascalParts(parts)
}

func SingularPascalName(name string) string {
	if name == "" {
		return ""
	}

	parts := strings.Split(KebabName(name), "-")
	if len(parts) > 0 {
		last := parts[len(parts)-1]
		switch {
		case strings.HasSuffix(last, "ies") && len(last) > 3:
			last = strings.TrimSuffix(last, "ies") + "y"
		case strings.HasSuffix(last, "s") && !strings.HasSuffix(last, "ss"):
			last = strings.TrimSuffix(last, "s")
		}
		parts[len(parts)-1] = last
	}
	return pascalParts(parts)
}

func ProductAlias(serviceSlug string) string {
	return "gcp-" + serviceSlug
}

func pascalParts(parts []string) string {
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
