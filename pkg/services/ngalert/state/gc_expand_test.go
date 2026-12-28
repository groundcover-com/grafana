package state

import (
	"context"
	"testing"

	"github.com/grafana/grafana-plugin-sdk-go/data"
	"github.com/stretchr/testify/require"

	"github.com/grafana/grafana/pkg/infra/log/logtest"
	"github.com/grafana/grafana/pkg/services/ngalert/eval"
	ngModels "github.com/grafana/grafana/pkg/services/ngalert/models"
)

func TestExpandAnnotationsAndLabels_GCMonitors(t *testing.T) {
	const monitorYaml = "display:\n  header: Job {{ labels.job }}\n"

	tests := []struct {
		name                string
		annotations         map[string]string
		labels              map[string]string
		expectedAnnotations map[string]string
		expectedLabels      map[string]string
		expectedErrors      int
	}{
		{
			name: "jinja2 monitor is kept for later rendering",
			annotations: map[string]string{
				gcMonitorYamlAnnotation:      monitorYaml,
				gcTemplateLanguageAnnotation: gcTemplateLanguageJinja2,
				gcIssueHeaderAnnotation:      "Job {{ labels.job }}",
				gcDescriptionAnnotation:      "{% if labels.env %}Env: {{ labels.env | upper }}{% endif %}",
			},
			labels: map[string]string{"owner": "{{ labels.job }}-team"},
		},
		{
			name: "jinja2 monitor without a declared language is kept for later rendering",
			annotations: map[string]string{
				gcMonitorYamlAnnotation: monitorYaml,
				gcIssueHeaderAnnotation: "Job {{ labels.job }}",
				gcDescriptionAnnotation: "Job: {{ alert.labels.job }}",
			},
		},
		{
			name: "go template monitor is expanded, its yaml is not",
			annotations: map[string]string{
				gcMonitorYamlAnnotation: "header: Job {{ $labels.job }}",
				gcIssueHeaderAnnotation: "Job {{ $labels.job }}",
			},
			labels: map[string]string{"owner": "{{ $labels.job }}-team"},
			expectedAnnotations: map[string]string{
				gcMonitorYamlAnnotation: "header: Job {{ $labels.job }}",
				gcIssueHeaderAnnotation: "Job backup",
			},
			expectedLabels: map[string]string{"owner": "backup-team"},
		},
		{
			name: "template that is valid in neither language is logged",
			annotations: map[string]string{
				gcMonitorYamlAnnotation: monitorYaml,
				gcIssueHeaderAnnotation: "Job {{ $labels.job | upper }}",
			},
			expectedErrors: 1,
		},
		{
			name:           "rule that is not a monitor logs like upstream",
			annotations:    map[string]string{"summary": "Job {{ labels.job }}"},
			expectedErrors: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.expectedAnnotations == nil {
				tt.expectedAnnotations = tt.annotations
			}
			if tt.expectedLabels == nil {
				tt.expectedLabels = tt.labels
			}
			logger := &logtest.Fake{}
			rule := &ngModels.AlertRule{Title: "Job failed", Annotations: tt.annotations, Labels: tt.labels}
			result := eval.Result{Instance: data.Labels{"job": "backup"}, State: eval.Alerting}

			labels, annotations := expandAnnotationsAndLabels(context.Background(), logger, rule, result, nil, nil)

			require.Equal(t, data.Labels(tt.expectedAnnotations), annotations)
			for k, v := range tt.expectedLabels {
				require.Equal(t, v, labels[k])
			}
			require.Equal(t, tt.expectedErrors, logger.ErrorLogs.Calls, logger.ErrorLogs.Message)
		})
	}
}
