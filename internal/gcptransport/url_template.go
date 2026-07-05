package gcptransport

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/cloudboss/unobin-library-gcp/config"
)

var templateTokenPattern = regexp.MustCompile(`\{\{\s*([A-Za-z0-9_]+)\s*\}\}`)

func ExpandURLTemplate(
	template string,
	inputs map[string]any,
	cfg *config.Configuration,
) (string, error) {
	values := configValues(cfg)
	for key, value := range inputs {
		if value == nil {
			continue
		}
		values[key] = fmt.Sprint(value)
	}

	var missing []string
	path := templateTokenPattern.ReplaceAllStringFunc(template, func(token string) string {
		matches := templateTokenPattern.FindStringSubmatch(token)
		name := matches[1]
		value, ok := values[name]
		if !ok {
			missing = append(missing, name)
			return token
		}
		return url.PathEscape(value)
	})
	if len(missing) > 0 {
		return "", fmt.Errorf("missing URL template value %s", strings.Join(missing, ", "))
	}
	return path, nil
}

func configValues(cfg *config.Configuration) map[string]string {
	values := make(map[string]string)
	if cfg == nil {
		return values
	}
	addStringValue(values, "project", cfg.Project)
	addStringValue(values, "billingProject", cfg.BillingProject)
	addStringValue(values, "billing-project", cfg.BillingProject)
	addStringValue(values, "region", cfg.Region)
	addStringValue(values, "zone", cfg.Zone)
	return values
}

func addStringValue(values map[string]string, name string, value *string) {
	if value != nil {
		values[name] = *value
	}
}
