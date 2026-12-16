# Trainings

Training work splits into four layers: courses (`list`, `get`, `create`, `update`, `delete`),
events/editions (`events`, `event`, `event-create`, `event-update`, `event-delete`, `event-publish`,
`event-cancel`), participants (`participants`, `participants-register`, `enrollments-update`,
`outcomes-record`), and annual training plans (`plans`, `plan`, `plan-create`, `plan-update`,
`plan-delete`, `plan-item*`, `plan-reviews`, `plan-review-*`). Inspect `talento trainings --agent
--help` and `talento commands --available --agent` first; roles and modules narrow what is exposed.

## Courses, categories, contributors, and lifecycle

- List categories with `talento trainings categories` before passing `--training-category-id` on
  `list`, `create`, or `update`. `trainings list` also filters by `--authoring-status`,
  `--external`, and `--limit`.
- `--feedback-mode` is `instant` (default) or `scheduled_surveys` (only course owners and training
  managers can change it on update).
- Skill links accept proficiency (`basic`, `intermediate`, `advanced`, `expert`) via `--skills`
  JSON. `--skill-ids` still works without a level; prefer `--skills`.
- An `--external` course is hosted elsewhere or delivered by an external company, with no in-app
  lessons. `--external-url` is optional; passing an empty URL on update clears it.
- Authoring lifecycle states are draft, in review, requested changes, published, and archived. Use
  the live lifecycle command (`submit-training-for-review`, `request-training-changes`,
  `approval-decide`, `publish-training`, `return-to-draft`, `archive-training`,
  `unarchive-training`, `duplicate-training-as-draft`) and report the returned state. Returning a
  published course to draft is a lifecycle write, not a delete.
- Manage course co-authors and reviewers with `contributor-add` and `contributor-remove`. Removing a
  contributor returns a preview until `talento action confirm`.

## Training events and participants

- `event-create` creates a draft edition for a published course. Omitting all audience flags leaves
  the creator as the initial audience; passing any audience flag replaces the entire audience.
- Passing `--training-plan-item-id` on `event-create` schedules a draft event directly onto that
  plan item (inheriting entity and visibility) and accepts only `--training-id`,
  `--training-plan-item-id`, `--name`, `--start-on`, `--end-on`, and `--attendance`. Use
  `event-update` afterwards for additional fields, or `event-link-plan-item` to attach an existing
  event (at most one plan item per event).
- `event-update` edits draft or published events (cancelled events are read-only). To clear a
  nullable field (such as unlinking `survey_id`, `entity_id`, `hours`, `location`, `start_on`, or
  `end_on`), pass explicit JSON `null` via `--input` (for example,
  `--input '{"training_event_id": 12, "survey_id": null}'`). Unlinking a survey also resets
  `mandatory` to `false` on scheduled events. Increasing `--max-participants` on a published event
  auto-promotes waitlisted learners.
- `event-publish`, `event-cancel`, and `event-delete` return previews first because publishing and
  cancelling notify employees and touch calendar bookings. Nothing happens until
  `talento action confirm`.
- Manage attendees with `participants`, `participants-register`, `enrollments-update` (`confirmed`,
  `withdrawn`, `cancelled`), and `outcomes-record` (`attended`, `approved`, `no_show`, `failed`).
  Opening seats promotes waitlisted learners when registration is open. Successful outcomes create
  completions, grant skills/rewards, and cannot be downgraded.

## Annual training plans, items, and reviews

- Annual plans (`plans`, `plan`, `plan-create`, `plan-update`, `plan-delete`) and planned actions
  (`plan-item`, `plan-item-create`, `plan-item-update`, `plan-item-delete`) are admin-managed.
  On `plan-item-update`, passing `--training-ids` replaces the ordered list of linked courses.
  Clear nullable fields with `--input` JSON `null`.
- Periodic reviews (`plan-reviews`, `plan-review-create`, `plan-review-update`,
  `plan-review-delete`) record one review per `evaluated_on` date per plan and can update item
  statuses/dates or add items via `--lines` JSON.
- Deleting a plan, plan item, or review returns a preview first. Deleting a review does not revert
  prior changes already applied to plan items.
