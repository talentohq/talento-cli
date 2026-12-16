# Changelog

## [1.0.14] - 2026-12-16

### Added

- `talento trainings categories`, `unarchive-training`, `contributor-add`, `contributor-remove`,
  and `approval-decide` extend course organization, lifecycle, contributor management, and
  approval decisions.
- `talento trainings events`, `event`, `event-create`, `event-update`, `event-delete`,
  `event-publish`, `event-cancel`, and `event-link-plan-item` manage training events (editions and
  sessions), including audience targeting and plan-item scheduling.
- `talento trainings participants`, `participants-register`, `enrollments-update`, and
  `outcomes-record` manage training event enrollments, waitlist promotion, and completion outcomes.
- `talento trainings plans`, `plan`, `plan-create`, `plan-update`, `plan-delete`, `plan-item`,
  `plan-item-create`, `plan-item-update`, `plan-item-delete`, `plan-reviews`,
  `plan-review-create`, `plan-review-update`, and `plan-review-delete` manage annual training
  plans, planned actions, and periodic reviews.
- `talento reports accounting` reads accounting ledger reports (`income_statement`,
  `balance_sheet`, `vat_summary`, and `account_balance`).
- `talento messages create` posts discussion messages on accessible records (chat rooms, articles,
  ideas, assignments, boarding actions, candidates, customers, goals, opportunities, projects,
  tasks, and training needs).
- `talento absences create` accepts `--office-name`, `--team-name`, and `--entity-name` for
  manager/admin group absences (previews before queuing background creation).
- `talento people list` accepts `--office-name`, `--team-name`, `--entity-name`, and `--page`.
- `talento schedules shift-create` and `shift-update` accept `--rotation-weeks` and `--end-on`.
- `talento purchases create-purchase-invoice` and `edit-purchase-invoice` accept
  `--invoice-number` and `--purchase-regime`; create also accepts `--lines` for VAT tax breakdowns.
- `talento customers create`/`update`, `talento providers create`/`update`, and
  `talento invoices create`/`update` accept payment preference fields (`--preferred-payment-method`,
  and on customers/providers `--payment-terms-days`, `--payment-request-day`, `--payment-notes`).
- `talento contacts list`, `talento leads list`, and `talento opportunities list` accept
  `--custom-field-filters` and `--custom-field-sort` for tracked scalar custom fields.
- `talento opportunities create` and `update` accept `--contact-id` and `--contact-name`; `update`
  also accepts `--clear-contact`.
- `talento trainings list` accepts `--authoring-status`, `--external`, `--limit`, and
  `--training-category-id`; `trainings create` and `update` accept `--feedback-mode` and
  `--training-category-id`.

### Changed

- `talento tasks list-employee-tasks` accepts `--status postponed`.
- Refreshed tool descriptions and `openWorldHint` metadata to match the updated Talento MCP
  gateway snapshot.

## [1.0.13] - 2026-11-20

### Added

- `talento projects list`, `create`, `update`, and `delete` manage projects. List hides archived
  projects unless a status asks for them. Create and update save immediately. Delete returns a
  preview. Archive a project with `update --status archived`.

### Changed

- `talento tasks create-task` tells you to pass the project name when the user named one, and to
  list projects first when they did not.

## [1.0.12] - 2026-11-03

### Added

- `talento visibility manage` reads or changes who can see a goal or a project.
  Leave off the add and remove flags to read the audience. Any add or remove flag
  updates that audience and leaves the other rows. A task is seen with its project.
  The person responsible for a goal stays in the audience. The change is saved immediately.

## [1.0.11] - 2026-11-03

### Added

- `talento goals create` and `talento goals update` accept `--responsible-name` and
  `--responsible-id`. The caller stays responsible unless a name is set. Admins can assign any
  active employee who is not external. Other people can assign themselves and employees they
  manage for goals. Prefer the name. Both commands still save immediately.

### Changed

- `talento goals list` treats scope `mine` as goals the caller is responsible for. `--employee-name`
  filters by that person. A goal created for someone else appears under their name or with
  `--scope all`. Detailed output names the creator and the responsible person.

## [1.0.10] - 2026-10-30

### Added

- `talento people create` adds an employee. Name is required, plus an email or a username and
  password. Office, team, manager, start date, national id, and company code are optional.
  The command returns a preview. Contract type, working category, and job are the company's
  defaults. It does not assign a permission group or a work schedule.

## [1.0.9] - 2026-10-24

### Added

- `talento absences create` and `talento absences update` accept `--open-ended` for a category
  that allows a blank return date. Omitting the end date still files a single day. On update,
  `--end-on` closes an open absence.

### Changed

- `talento appointments manage` accepts `delete` for an appointment that is already cancelled.
  Delete does not email the guest and still returns a preview.
- `talento trainings create` and `talento trainings update` treat `--external-url` as optional.
  An empty URL on update clears it. `--external` means an external company delivers the course
  or it is hosted elsewhere, with no in-app lessons.

## [1.0.8] - 2026-10-03

### Added

- Schedule catalog commands: `talento schedules category-create`, `category-update`,
  `pattern-create`, `pattern-update`, `set-hours`, `shift-create`, `shift-update`,
  `assignment-update`, `assignment-remove`, and `reschedule-decide`.
- CRM catalogue, automation, dashboard, and comment commands, plus `talento leads qualify`,
  `talento leads disqualify`, and `talento opportunities convert-to-invoice`.
- Agent skill guidance for schedule settings, on-call reschedules, clock-in review details,
  and the expanded CRM surface.

### Changed

- `talento schedules assign` accepts a rotating shift. `--schedule-category-name` is optional
  when that shift has one pattern.
- `talento schedules reschedule-create`, `reschedule-update`, and `manage` accept on-call
  changes. `--start-on` and `--end-on` are no longer required on create and manage.
- `talento invoices list` includes every status unless `--status` names one.
- Opportunity create and update accept an owner and product lines. Contact create and update
  accept a provider.
- Onboarding template actions document `responsible=direct` as the employee's direct manager.

## [1.0.7] - 2026-09-30

### Added

- `talento recruitment candidate-create` adds a candidate by hand to a job offer.
  Name and email are required. A step that emails the candidate returns a preview first.
- `talento recruitment candidate-skill-add`, `candidate-skill-update`, and
  `candidate-skill-remove` record a catalog skill on a candidate, including the
  obtained date and notes.
- Detailed `talento recruitment candidates` includes each skill's obtained date,
  notes, and system id.

### Changed

- Agent skill guidance covers adding a candidate and maintaining their skills.

## [1.0.6] - 2026-09-29

### Added

- `talento surveys update`, plus audience, frequency, notification, and activation on
  `talento surveys create` and `talento surveys update`.
- `talento evaluations update`, plus audience, frequency, notification, activation, and who
  evaluates on `talento evaluations create` and `talento evaluations update`.
- Agent skill guidance for writing an NPS, poll, feedback, or climate survey, and a
  performance evaluation from existing competencies or new ones.

### Changed

- A performance evaluation stays a draft until activation is requested. Questions are generated
  once a round is active.

## [1.0.5] - 2026-09-16

### Added

- `talento time now` maps `get_current_datetime` so agents use the company clock instead of guessing.
- Goal checklist commands: `talento goals list-actions`, `create-action`, `update-action`, `delete-action`.
- Training flags `--external`, `--external-url`, and `--skills` (optional proficiency per skill).

### Changed

- `talento tasks create-task` is project-only. Goal checklists use the new goals action commands.
- Agent skill: resolve relative dates with `talento time now --agent`; distinguish project tasks,
  goal actions, and personal todos.

### Breaking

- Removed unused `--response-format` from `talento time list-clock-ins`, `talento goals comments`,
  and `talento schedules list` (the live MCP tools no longer accept it).

## [1.0.4] - 2026-09-05

### Added

- Meeting question templates as `talento meetings list|create|update|delete` (1:1s and hiring
  interviews).
- `talento trainings return-to-draft` for moving a published course back to draft.
- `talento crm edit-crm-custom-field` and lead custom-field observation history
  (`talento leads record-custom-field-observation`, `talento leads list-custom-field-observations`).
- Additive CRM flags: `--position` and `--track-history` on custom-field create, plus `field_uuid`
  on `custom_fields` JSON input.

## [1.0.3] - 2026-09-02

### Fixed

- `talento skill install`, `update`, and `remove` printed a blank `Talento setup:` line instead of
  the managed files that were installed, updated, unchanged, or removed.

## [1.0.2] - 2026-09-02

### Added

- Grok Build TUI (`grok`) as a managed coding-agent integration. `talento skill install --agent grok`
  writes the canonical skill to `~/.grok/skills/talento` (user) or `.grok/skills/talento` (project).
  Releases attach `talento-grok-wrapper_<version>.zip`.

## [1.0.1] - 2026-09-02

### Fixed

- The verified `install.sh` accepts macOS/BSD tar members named `./talento` as well as `talento`.
  v1.0.0 macOS archives failed after Sigstore verification because the installer required the
  unprefixed name.

### Changed

- Homebrew 6 requires `brew trust talentohq/tap` before the cask will load. Homebrew casks are
  macOS-only; Linux users should use `install.sh` or the `.deb` / `.rpm` / `.apk` packages.

## [1.0.0] - 2026-09-02

### Added

- First stable release of the native TalentoHQ CLI: Developer ID signed and notarized macOS
  binaries, Linux archives and `deb` / `rpm` / `apk` packages, Homebrew cask, Nix, `go install`,
  and a Sigstore-verified `install.sh`.

Windows packages are withheld until Authenticode signing is available.
