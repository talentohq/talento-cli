package schema

import "testing"

func TestDomainForDoesNotTreatReviewAsView(t *testing.T) {
	for _, name := range []string{
		"submit_training_for_review",
		"list_training_plan_reviews",
		"create_training_plan_review",
		"update_training_plan_review",
		"delete_training_plan_review",
	} {
		t.Run(name, func(t *testing.T) {
			if got, want := domainFor(name), "trainings"; got != want {
				t.Fatalf("domainFor(%s) = %q, want %q", name, got, want)
			}
		})
	}
}

func TestDomainForViewTools(t *testing.T) {
	for _, name := range []string{"list_views", "read_view", "preview_view", "edit_view", "write_view"} {
		t.Run(name, func(t *testing.T) {
			if got, want := domainFor(name), "views"; got != want {
				t.Fatalf("domainFor(%s) = %q, want %q", name, got, want)
			}
		})
	}
}

func TestDomainForCompanyClockIsTime(t *testing.T) {
	if got, want := domainFor("get_current_datetime"), "time"; got != want {
		t.Fatalf("domainFor(get_current_datetime) = %q, want %q", got, want)
	}
}

func TestNewGatewayToolsMapToStableCommands(t *testing.T) {
	tests := []struct {
		tool, domain, command string
	}{
		{"list_meeting_templates", "meetings", "list"},
		{"create_meeting_template", "meetings", "create"},
		{"update_meeting_template", "meetings", "update"},
		{"delete_meeting_template", "meetings", "delete"},
		{"return_training_to_draft", "trainings", "return-to-draft"},
		{"edit_crm_custom_field", "crm", "edit-crm-custom-field"},
		{"record_lead_custom_field_observation", "leads", "record-custom-field-observation"},
		{"list_lead_custom_field_observations", "leads", "list-custom-field-observations"},
		{"get_current_datetime", "time", "now"},
		{"list_goal_actions", "goals", "list-actions"},
		{"create_goal_action", "goals", "create-action"},
		{"update_goal_action", "goals", "update-action"},
		{"delete_goal_action", "goals", "delete-action"},
		{"create_employee", "people", "create"},
		{"manage_visibility", "visibility", "manage"},
		{"list_projects", "projects", "list"},
		{"create_project", "projects", "create"},
		{"edit_project", "projects", "update"},
		{"delete_project", "projects", "delete"},
		{"create_candidate", "recruitment", "candidate-create"},
		{"add_candidate_skill", "recruitment", "candidate-skill-add"},
		{"update_candidate_skill", "recruitment", "candidate-skill-update"},
		{"remove_candidate_skill", "recruitment", "candidate-skill-remove"},
		{"create_shift", "schedules", "shift-create"},
		{"update_shift", "schedules", "shift-update"},
		{"set_schedule_hours", "schedules", "set-hours"},
		{"create_schedule", "schedules", "pattern-create"},
		{"decide_reschedule", "schedules", "reschedule-decide"},
		{"list_closing_factors", "opportunities", "closing-factors"},
		{"convert_opportunity_to_invoice", "opportunities", "convert-to-invoice"},
		{"qualify_lead", "leads", "qualify"},
		{"disqualify_lead", "leads", "disqualify"},
		{"get_crm_dashboard", "crm", "dashboard"},
		{"create_customer_category", "customers", "category-create"},
		{"create_provider_category", "providers", "category-create"},
		{"list_crm_automation_rules", "crm", "automations"},
		{"get_accounting_report", "reports", "accounting"},
		{"create_message", "messages", "create"},
		{"list_training_categories", "trainings", "categories"},
		{"unarchive_training", "trainings", "unarchive-training"},
		{"add_training_contributor", "trainings", "contributor-add"},
		{"remove_training_contributor", "trainings", "contributor-remove"},
		{"decide_training_approval", "trainings", "approval-decide"},
		{"list_training_events", "trainings", "events"},
		{"get_training_event", "trainings", "event"},
		{"create_training_event", "trainings", "event-create"},
		{"update_training_event", "trainings", "event-update"},
		{"delete_training_event", "trainings", "event-delete"},
		{"publish_training_event", "trainings", "event-publish"},
		{"cancel_training_event", "trainings", "event-cancel"},
		{"link_training_event_to_plan_item", "trainings", "event-link-plan-item"},
		{"list_training_participants", "trainings", "participants"},
		{"register_training_participants", "trainings", "participants-register"},
		{"update_training_participant_enrollments", "trainings", "enrollments-update"},
		{"record_training_participant_outcomes", "trainings", "outcomes-record"},
		{"list_training_plans", "trainings", "plans"},
		{"get_training_plan", "trainings", "plan"},
		{"create_training_plan", "trainings", "plan-create"},
		{"update_training_plan", "trainings", "plan-update"},
		{"delete_training_plan", "trainings", "plan-delete"},
		{"get_training_plan_item", "trainings", "plan-item"},
		{"create_training_plan_item", "trainings", "plan-item-create"},
		{"update_training_plan_item", "trainings", "plan-item-update"},
		{"delete_training_plan_item", "trainings", "plan-item-delete"},
		{"list_training_plan_reviews", "trainings", "plan-reviews"},
		{"create_training_plan_review", "trainings", "plan-review-create"},
		{"update_training_plan_review", "trainings", "plan-review-update"},
		{"delete_training_plan_review", "trainings", "plan-review-delete"},
	}
	for _, test := range tests {
		t.Run(test.tool, func(t *testing.T) {
			if got, want := domainFor(test.tool), test.domain; got != want {
				t.Fatalf("domainFor(%s) = %q, want %q", test.tool, got, want)
			}
			if got, want := commandFor(test.domain, test.tool), test.command; got != want {
				t.Fatalf("commandFor(%s) = %q, want %q", test.tool, got, want)
			}
		})
	}
}
