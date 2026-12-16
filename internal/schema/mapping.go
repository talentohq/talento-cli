package schema

import "strings"

func BuildManifest(snapshot Snapshot, snapshotData []byte) Manifest {
	manifest := Manifest{
		ManifestVersion: 1,
		SnapshotVersion: snapshot.SnapshotVersion,
		SnapshotDigest:  SnapshotDigest(snapshotData),
		Endpoint:        snapshot.Endpoint,
		Tools:           make([]ToolMapping, 0, len(snapshot.Tools)),
		Resources:       make([]ResourceMapping, 0, len(snapshot.Resources)),
	}
	used := make(map[string]int)
	for _, tool := range snapshot.Tools {
		domain := domainFor(tool.Name)
		command := commandFor(domain, tool.Name)
		path := domain + " " + command
		if used[path] > 0 {
			command += "-" + tool.Name
		}
		used[domain+" "+command]++
		manifest.Tools = append(manifest.Tools, ToolMapping{
			Tool: tool.Name, Domain: domain, Command: command, ReadOnly: tool.Annotations.ReadOnlyHint,
		})
	}
	for _, resource := range snapshot.Resources {
		manifest.Resources = append(manifest.Resources, ResourceMapping{
			Resource: resource.Name, URITemplate: resource.URI, Command: "resources read",
		})
	}
	return manifest
}

func domainFor(name string) string {
	switch {
	case name == "confirm_action":
		return "action"
	case name == "get_current_datetime":
		return "time"
	case hasToken(name, "view", "views") || name == "create_version" || name == "list_versions":
		return "views"
	case strings.Contains(name, "training") || strings.Contains(name, "topic") || strings.Contains(name, "lesson") || strings.Contains(name, "segment"):
		return "trainings"
	case strings.Contains(name, "job_offer") || strings.Contains(name, "candidate"):
		return "recruitment"
	case strings.Contains(name, "onboarding") || strings.Contains(name, "boarding_action"):
		return "onboarding"
	case strings.Contains(name, "meeting_template"):
		return "meetings"
	case strings.Contains(name, "evaluation"):
		return "evaluations"
	case strings.Contains(name, "survey"):
		return "surveys"
	case strings.Contains(name, "competenc") || strings.Contains(name, "skill"):
		return "skills"
	case name == "manage_visibility":
		return "visibility"
	case strings.Contains(name, "goal"):
		return "goals"
	case strings.Contains(name, "personal_todo"):
		return "todos"
	case strings.Contains(name, "task"):
		return "tasks"
	case name == "list_projects" || name == "create_project" || name == "edit_project" || name == "delete_project":
		return "projects"
	case strings.Contains(name, "absence"):
		return "absences"
	case strings.Contains(name, "expense"):
		return "expenses"
	case strings.Contains(name, "appointment"):
		return "appointments"
	case strings.Contains(name, "schedule") || strings.Contains(name, "reschedule") || strings.Contains(name, "availabilit") || strings.Contains(name, "shift"):
		return "schedules"
	case strings.Contains(name, "clock_in") || strings.Contains(name, "activity"):
		return "time"
	case strings.Contains(name, "employee") || strings.Contains(name, "job_categories"):
		return "people"
	case strings.Contains(name, "document"):
		return "documents"
	case strings.Contains(name, "customer"):
		return "customers"
	case strings.Contains(name, "contact"):
		return "contacts"
	case strings.Contains(name, "lead"):
		return "leads"
	case strings.Contains(name, "opportunit") || strings.Contains(name, "closing_factor"):
		return "opportunities"
	case strings.Contains(name, "invoice") && !strings.Contains(name, "purchase"):
		return "invoices"
	case strings.Contains(name, "purchase"):
		return "purchases"
	case strings.Contains(name, "provider"):
		return "providers"
	case strings.Contains(name, "item"):
		return "items"
	case strings.Contains(name, "assignment") || strings.Contains(name, "crm"):
		return "crm"
	case name == "get_accounting_report":
		return "reports"
	case name == "create_message":
		return "messages"
	case strings.Contains(name, "changelog"):
		return "reports"
	default:
		return "projects"
	}
}

func hasToken(name string, candidates ...string) bool {
	for _, token := range strings.Split(name, "_") {
		for _, candidate := range candidates {
			if token == candidate {
				return true
			}
		}
	}
	return false
}

var commandOverrides = map[string]string{
	"confirm_action":                          "confirm",
	"get_current_datetime":                    "now",
	"list_goal_actions":                       "list-actions",
	"create_goal_action":                      "create-action",
	"update_goal_action":                      "update-action",
	"delete_goal_action":                      "delete-action",
	"list_employees":                          "list",
	"get_employee":                            "get",
	"create_employee":                         "create",
	"list_absence_categories":                 "categories",
	"list_absences":                           "list",
	"create_absence":                          "create",
	"update_absence":                          "update",
	"list_expense_categories":                 "categories",
	"list_expenses":                           "list",
	"create_expense":                          "create",
	"list_schedules":                          "list",
	"list_schedule_catalog":                   "catalog",
	"manage_schedule":                         "manage",
	"assign_schedule":                         "assign",
	"get_employee_schedule":                   "employee",
	"list_reschedules":                        "reschedules",
	"create_reschedule":                       "reschedule-create",
	"update_reschedule":                       "reschedule-update",
	"swap_availabilities":                     "swap",
	"update_schedule_assignment":              "assignment-update",
	"remove_schedule_assignment":              "assignment-remove",
	"create_schedule_category":                "category-create",
	"update_schedule_category":                "category-update",
	"create_schedule":                         "pattern-create",
	"update_schedule":                         "pattern-update",
	"set_schedule_hours":                      "set-hours",
	"create_shift":                            "shift-create",
	"update_shift":                            "shift-update",
	"decide_reschedule":                       "reschedule-decide",
	"list_appointments":                       "list",
	"get_appointment":                         "get",
	"create_appointment":                      "create",
	"manage_appointment":                      "manage",
	"list_appointment_slots":                  "slots",
	"list_goals":                              "list",
	"create_goal":                             "create",
	"edit_goal":                               "update",
	"list_projects":                           "list",
	"create_project":                          "create",
	"edit_project":                            "update",
	"delete_project":                          "delete",
	"manage_visibility":                       "manage",
	"list_goal_comments":                      "comments",
	"create_goal_status_update":               "status-update",
	"list_skills":                             "list",
	"list_employee_skills":                    "employees",
	"list_trainings":                          "list",
	"list_training_categories":                "categories",
	"get_training":                            "get",
	"create_training":                         "create",
	"update_training":                         "update",
	"delete_training":                         "delete",
	"unarchive_training":                      "unarchive-training",
	"add_training_contributor":                "contributor-add",
	"remove_training_contributor":             "contributor-remove",
	"decide_training_approval":                "approval-decide",
	"list_training_events":                    "events",
	"get_training_event":                      "event",
	"create_training_event":                   "event-create",
	"update_training_event":                   "event-update",
	"delete_training_event":                   "event-delete",
	"publish_training_event":                  "event-publish",
	"cancel_training_event":                   "event-cancel",
	"link_training_event_to_plan_item":        "event-link-plan-item",
	"list_training_participants":              "participants",
	"register_training_participants":          "participants-register",
	"update_training_participant_enrollments": "enrollments-update",
	"record_training_participant_outcomes":    "outcomes-record",
	"list_training_plans":                     "plans",
	"get_training_plan":                       "plan",
	"create_training_plan":                    "plan-create",
	"update_training_plan":                    "plan-update",
	"delete_training_plan":                    "plan-delete",
	"get_training_plan_item":                  "plan-item",
	"create_training_plan_item":               "plan-item-create",
	"update_training_plan_item":               "plan-item-update",
	"delete_training_plan_item":               "plan-item-delete",
	"list_training_plan_reviews":              "plan-reviews",
	"create_training_plan_review":             "plan-review-create",
	"update_training_plan_review":             "plan-review-update",
	"delete_training_plan_review":             "plan-review-delete",
	"get_accounting_report":                   "accounting",
	"create_message":                          "create",
	"list_surveys":                            "list",
	"create_survey":                           "create",
	"update_survey":                           "update",
	"get_survey_results":                      "results",
	"list_evaluations":                        "list",
	"create_evaluation":                       "create",
	"update_evaluation":                       "update",
	"get_evaluation_results":                  "results",
	"list_job_offers":                         "offers",
	"create_job_offer":                        "offer-create",
	"update_job_offer":                        "offer-update",
	"list_candidates":                         "candidates",
	"create_candidate":                        "candidate-create",
	"move_candidate":                          "candidate-move",
	"rate_candidate":                          "candidate-rate",
	"add_candidate_skill":                     "candidate-skill-add",
	"update_candidate_skill":                  "candidate-skill-update",
	"remove_candidate_skill":                  "candidate-skill-remove",
	"list_onboardings":                        "list",
	"create_onboarding_template":              "template-create",
	"update_onboarding_template":              "template-update",
	"update_boarding_action":                  "action-update",
	"list_meeting_templates":                  "list",
	"create_meeting_template":                 "create",
	"update_meeting_template":                 "update",
	"delete_meeting_template":                 "delete",
	"return_training_to_draft":                "return-to-draft",
	"record_lead_custom_field_observation":    "record-custom-field-observation",
	"list_lead_custom_field_observations":     "list-custom-field-observations",
	"list_personal_todos":                     "list",
	"create_personal_todo":                    "create",
	"update_personal_todo":                    "update",
	"delete_personal_todo":                    "delete",
	"list_customers":                          "list",
	"get_customer":                            "get",
	"create_customer":                         "create",
	"edit_customer":                           "update",
	"list_customer_categories":                "categories",
	"create_customer_category":                "category-create",
	"edit_customer_category":                  "category-update",
	"delete_customer_category":                "category-delete",
	"create_customer_stage_category":          "stage-create",
	"edit_customer_stage_category":            "stage-update",
	"delete_customer_stage_category":          "stage-delete",
	"list_contacts":                           "list",
	"create_contact":                          "create",
	"edit_contact":                            "update",
	"list_leads":                              "list",
	"create_lead":                             "create",
	"edit_lead":                               "update",
	"convert_lead":                            "convert",
	"qualify_lead":                            "qualify",
	"disqualify_lead":                         "disqualify",
	"create_lead_source":                      "source-create",
	"edit_lead_source":                        "source-update",
	"delete_lead_source":                      "source-delete",
	"list_opportunities":                      "list",
	"get_opportunity":                         "get",
	"create_opportunity":                      "create",
	"edit_opportunity":                        "update",
	"close_opportunity":                       "close",
	"reopen_opportunity":                      "reopen",
	"list_opportunity_stages":                 "stages",
	"list_opportunity_stage_logs":             "stage-logs",
	"create_opportunity_stage":                "stage-create",
	"edit_opportunity_stage":                  "stage-update",
	"delete_opportunity_stage":                "stage-delete",
	"list_closing_factors":                    "closing-factors",
	"create_closing_factor":                   "closing-factor-create",
	"edit_closing_factor":                     "closing-factor-update",
	"delete_closing_factor":                   "closing-factor-delete",
	"convert_opportunity_to_invoice":          "convert-to-invoice",
	"list_providers":                          "list",
	"create_provider":                         "create",
	"edit_provider":                           "update",
	"list_provider_categories":                "categories",
	"create_provider_category":                "category-create",
	"edit_provider_category":                  "category-update",
	"delete_provider_category":                "category-delete",
	"list_items":                              "list",
	"create_item":                             "create",
	"edit_item":                               "update",
	"list_invoices":                           "list",
	"get_invoice":                             "get",
	"create_invoice":                          "create",
	"edit_invoice":                            "update",
	"send_invoice":                            "send",
	"reopen_invoice":                          "reopen",
	"list_views":                              "list",
	"list_versions":                           "versions",
	"read_view":                               "read",
	"preview_view":                            "preview",
	"edit_view":                               "edit",
	"write_view":                              "write",
	"create_version":                          "version-create",
	"get_crm_dashboard":                       "dashboard",
	"list_crm_comments":                       "comments",
	"create_crm_comment":                      "comment-create",
	"create_assignment_category":              "assignment-category-create",
	"edit_assignment_category":                "assignment-category-update",
	"delete_assignment_category":              "assignment-category-delete",
	"list_crm_automation_rules":               "automations",
	"get_crm_automation_rule":                 "automation",
	"create_crm_automation_rule":              "automation-create",
	"edit_crm_automation_rule":                "automation-update",
	"delete_crm_automation_rule":              "automation-delete",
}

func commandFor(_ string, name string) string {
	if command, ok := commandOverrides[name]; ok {
		return command
	}
	return strings.ReplaceAll(name, "_", "-")
}
