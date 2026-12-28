package state

import (
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/grafana/grafana/pkg/infra/log"
	ngModels "github.com/grafana/grafana/pkg/services/ngalert/models"
	"github.com/grafana/grafana/pkg/services/ngalert/state/template"
)

const (
	gcMonitorYamlAnnotation      = "_gc_monitor_yaml"
	gcIssueHeaderAnnotation      = "_gc_issue_header"
	gcDescriptionAnnotation      = "_gc_description"
	gcTemplateLanguageAnnotation = "_gc_template_language"
	gcTemplateLanguageJinja2     = "jinja2"
)

// expandGC expands a rule's labels or annotations as Go templates, like expand.
// Jinja2 texts of groundcover monitors are kept as they are, because they are rendered after
// evaluation. A template is logged as an error only if it is valid in neither language.
func expandGC(ctx context.Context, logger log.Logger, rule *ngModels.AlertRule, original map[string]string, data template.Data, externalURL *url.URL, evaluatedAt time.Time) map[string]string {
	if _, isMonitor := rule.Annotations[gcMonitorYamlAnnotation]; !isMonitor {
		expanded, _ := expand(ctx, logger, rule.Title, original, data, externalURL, evaluatedAt)
		return expanded
	}

	isJinja2 := rule.Annotations[gcTemplateLanguageAnnotation] == gcTemplateLanguageJinja2
	expanded := make(map[string]string, len(original))
	for k, v := range original {
		expanded[k] = v
		if k == gcMonitorYamlAnnotation || isJinja2 && (k == gcIssueHeaderAnnotation || k == gcDescriptionAnnotation) {
			continue
		}
		result, err := template.Expand(ctx, rule.Title, v, data, externalURL, evaluatedAt)
		if err == nil {
			expanded[k] = result
		} else if jinja2Err := template.ValidateJinja2(v); jinja2Err != nil {
			logger.Error("Error in expanding template", "error", errors.Join(err, jinja2Err))
		}
	}
	return expanded
}
