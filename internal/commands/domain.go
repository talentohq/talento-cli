package commands

import (
	"context"
	"fmt"
	"strings"

	baseoutput "github.com/basecamp/cli/output"
	"github.com/spf13/cobra"
	"github.com/talentohq/talento-cli/internal/app"
	"github.com/talentohq/talento-cli/internal/mcpclient"
	"github.com/talentohq/talento-cli/internal/schema"
)

func newDomainCommand(talento *app.App, domain string, toolNames []string) *cobra.Command {
	command := &cobra.Command{Use: domain, Short: domainDescriptions[domain]}
	command.Example = domainExamples[domain]
	if command.Short == "" {
		command.Short = "Talento " + domain + " operations."
	}
	if len(toolNames) == 0 {
		command.Long = command.Short + " The reviewed gateway snapshot exposes no dedicated tool in this domain; use `talento commands --available` to inspect the current profile."
		command.Args = cobra.NoArgs
		command.RunE = func(cmd *cobra.Command, _ []string) error { return cmd.Help() }
	}
	for _, name := range toolNames {
		tool, ok := schema.ToolByName(talento.Snapshot, name)
		if !ok {
			continue
		}
		mapping := mappingFor(talento, name)
		command.AddCommand(newGeneratedToolCommand(talento, tool, mapping.Command))
	}
	return command
}

func mappingFor(talento *app.App, tool string) schema.ToolMapping {
	for _, mapping := range talento.Manifest.Tools {
		if mapping.Tool == tool {
			return mapping
		}
	}
	return schema.ToolMapping{Tool: tool, Domain: "tools", Command: strings.ReplaceAll(tool, "_", "-")}
}

func newGeneratedToolCommand(talento *app.App, tool schema.Tool, commandName string) *cobra.Command {
	command := &cobra.Command{
		Use:     commandName,
		Short:   shortDescription(tool.Description),
		Long:    strings.TrimSpace(tool.Description),
		Example: toolExamples[tool.Name],
		Args:    cobra.NoArgs,
		Annotations: map[string]string{
			schemaToolAnnotation: tool.Name,
		},
	}
	input := addSchemaFlags(command, tool)
	command.RunE = func(cmd *cobra.Command, _ []string) error {
		execution, err := executeValidatedTool(cmd.Context(), cmd, input, tool, talento.ExecuteTool)
		if err != nil {
			return err
		}
		return writeToolExecution(talento, execution)
	}
	return markRequiresAuth(command)
}

func executeValidatedTool(
	ctx context.Context,
	command *cobra.Command,
	input *schemaInput,
	tool schema.Tool,
	execute func(context.Context, string, map[string]any) (*app.ToolExecution, error),
) (*app.ToolExecution, error) {
	arguments, err := validatedArguments(command, input, tool)
	if err != nil {
		return nil, err
	}
	return execute(ctx, tool.Name, arguments)
}

var domainExamples = map[string]string{
	"people": `  talento people list --name Ana
  talento people get --employee-id 42 --json
  talento people create --name "Ana López" --email ana@example.com --office-name Madrid --team-name Engineering`,
	"time": `  talento time now
  talento time list-clock-ins --start-date 2026-09-01 --end-date 2026-09-07`,
	"absences": `  talento absences list --start-date 2026-09-01 --end-date 2026-09-30
  talento absences create --input-file request.json`,
	"goals": `  talento goals list --name Q3
  talento goals create --name "Increase retention" --responsible-name "Ana López"
  talento goals list-actions --goal-name "Increase retention"`,
	"visibility": `  talento visibility manage --record-type goal --record-name "Increase retention"
  talento visibility manage --record-type project --record-name Website --add-teams-item Sales`,
	"projects": `  talento projects list --name Website
  talento projects create --name Website
  talento projects update --find-by-name Website --status archived
  talento projects delete --find-by-name Website`,
	"messages": `  talento messages create --target-type project --find-by-name Website --body "Design review ready."
  talento messages create --target-type goal --find-by-name "Increase retention" --body "Syncing with sales tomorrow."`,
	"reports": `  talento reports accounting --report income_statement --from 2026-01-01 --to 2026-12-31
  talento reports create-changelog --title "Weekly update" --content "Completed onboarding"`,
	"trainings": `  talento trainings list --name onboarding --json
  talento trainings categories --json
  talento trainings events --status published --json
  talento trainings plans --year 2026 --json`,
	"meetings": `  talento meetings list --for meetings --json
  talento meetings create --name "First interview — company" --show-in-job-step --job-step-template-names-item "First interview"`,
}

var toolExamples = map[string]string{
	"list_employees": `  talento people list --name Ana
  talento people list --team-id 12 --json`,
	"create_employee":          `  talento people create --name "Ana López" --email ana@example.com --office-name Madrid --team-name Engineering`,
	"get_current_datetime":     `  talento time now --agent`,
	"list_goal_actions":        `  talento goals list-actions --goal-name "Increase retention"`,
	"create_goal":              `  talento goals create --name "Increase retention" --responsible-name "Ana López"`,
	"edit_goal":                `  talento goals update --find-by-name "Increase retention" --responsible-name "Ana López"`,
	"manage_visibility":        `  talento visibility manage --record-type goal --record-name "Increase retention" --add-employees-item "Ana López"`,
	"list_projects":            `  talento projects list --name Website --response-format detailed`,
	"create_project":           `  talento projects create --name Website --start-on 2026-11-20`,
	"edit_project":             `  talento projects update --find-by-name Website --status archived`,
	"delete_project":           `  talento projects delete --find-by-name Website`,
	"create_message":           `  talento messages create --target-type project --find-by-name Website --body "Design review ready."`,
	"create_goal_action":       `  talento goals create-action --name "Draft survey" --goal-name "Increase retention"`,
	"list_absences":            `  talento absences list --start-date 2026-09-01 --end-date 2026-09-30 --status approved`,
	"get_accounting_report":    `  talento reports accounting --report income_statement --from 2026-01-01 --to 2026-12-31`,
	"create_changelog":         `  talento reports create-changelog --title "Weekly update" --content "Completed onboarding"`,
	"list_trainings":           `  talento trainings list --name onboarding --json`,
	"list_training_categories": `  talento trainings categories --json`,
	"list_training_events":     `  talento trainings events --status published --json`,
	"create_training_event":    `  talento trainings event-create --training-id 42 --name "Q1 Onboarding Session" --start-on 2026-03-10`,
	"list_training_plans":      `  talento trainings plans --year 2026 --json`,
	"list_meeting_templates":   `  talento meetings list --for meetings --json`,
	"create_meeting_template":  `  talento meetings create --name "First interview — company" --show-in-job-step --job-step-template-names-item "First interview"`,
}

func writeToolExecution(talento *app.App, execution *app.ToolExecution) error {
	state := execution.Result.State
	summary := "Talento returned a result."
	var breadcrumbs []baseoutput.Breadcrumb
	switch state {
	case mcpclient.StateCommitted:
		summary = "Action completed and persisted."
	case mcpclient.StateSubmitted:
		summary = "Request submitted; an approval may still be pending."
	case mcpclient.StatePreview:
		summary = "Preview returned; nothing has been executed."
		if execution.Result.PreviewID != "" {
			breadcrumbs = append(breadcrumbs, app.Breadcrumb("confirm", "talento action confirm "+execution.Result.PreviewID, "Confirm this exact preview."))
		}
	}
	meta := map[string]any{"profile": execution.Profile, "state": state}
	return talento.Output().Success(execution, summary, breadcrumbs, meta)
}

func callTool(ctx context.Context, talento *app.App, name string, arguments map[string]any) error {
	execution, err := talento.ExecuteTool(ctx, name, arguments)
	if err != nil {
		return err
	}
	return writeToolExecution(talento, execution)
}

func unavailableToolError(name string) error {
	return fmt.Errorf("tool %q is not available to the selected profile; Talento role, permission, module, and tenant rules are server-authoritative", name)
}
