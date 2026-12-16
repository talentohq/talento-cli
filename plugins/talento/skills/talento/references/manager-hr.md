# Manager and HR workflows

Managers and HR/admin users can see different people and operations. Never assume that a manager has
admin-wide access; inspect the live catalogue and the applied scope.

## People and schedules

- Resolve employees by name and verify the returned employee before acting on another person.
  `talento people list` filters by `--office-name`, `--team-name`, and `--entity-name` (prefer names
  over numeric IDs) and paginates at 100 people per `--page`.
- `talento people create` adds a person. Use it when the user asks to add, hire, or register someone, including when `people list` finds nobody. It always returns a preview. Nothing is saved until `talento action confirm`.
- Ask for an email, or a username and a password. Do not invent either. Pass office, team, manager, start date, NIF or DNI (`--id-code`), and company code (`--custom-code`) when the user gave them. If office or team is omitted and the company has several, the server lists them and creates nothing.
- Read the preview's contract, working category, and job before confirming. Those are the company's defaults. This command cannot set them, a permission group, or a work schedule. "Default" or "basic" permissions means leave that alone.
- `--notify-email` and `--create-onboarding` only when the user asked. A future start date is reported as onboarding. A named work schedule is a later `talento schedules assign`, after the person exists. Do not claim the person was added from the preview alone.
- Scheduling, swaps, assignments, and bulk clock-in generation often return previews. The live state
  decides; do not memorize a universal confirmation rule.
- A successful absence, reschedule, booking, or other request may still be pending approval. Preserve
  its lifecycle state.
- Omitting an absence end date files a single day. `--open-ended` leaves the return date blank, and
  only when that category's listing says it can. Pass `--end-on` to close an open absence; that wins
  over `--open-ended`.
- `talento absences create` also supports manager/admin group mode via `--office-name`,
  `--team-name`, or `--entity-name` (`--entity-name` may pair with `--office-name` to disambiguate;
  do not mix `--team-name` with office/entity or mix group and individual targets). Individual mode
  commits immediately; group mode previews first, defaults to approved, queues background creation
  on `talento action confirm`, and does not allow `--open-ended`.
- `talento appointments manage` can approve, decline, cancel, or delete. Delete applies only to an
  appointment that is already cancelled, does not email the guest, and still returns a preview.
- The schedule catalog and a person's assignment are different writes. List the catalog before naming
  a category, weekly pattern, or rotating shift.
- `talento schedules category-create`, `category-update`, `pattern-create`, `pattern-update`,
  `set-hours`, `shift-create`, and `shift-update` change that catalog. They preview and wait for
  confirmation. Weekdays on `set-hours` are 0 Sunday through 6 Saturday. Other weekdays stay as they are.
  Rotating shifts accept `--rotation-weeks` (default 1) and optional `--end-on` (pass an empty
  string on `shift-update` to clear it).
- `talento schedules assign` names a category or a rotating shift. A shift with one pattern can omit
  the category. `assignment-update` and `assignment-remove` need the person and the date the
  assignment applies. Omitting the end date on an assignment replaces the current schedule from the
  start date; including it is a temporary override.
- An ordinary reschedule uses a date range plus a category, shift, or colleague. An on-call request
  uses `request_kind=on_call`, `on_call_date`, and `on_call_mode` (`change`, `cover`, or `swap`).
  Cover names who takes the shift. Swap names the colleague and their on-call date.
- Managers approve or reject a pending request with `talento schedules reschedule-decide`. Passing
  `approved` on create, update, or manage applies the change after confirmation. An on-call change
  with no replacement has to be completed before it can be approved.
- Manager and admin clock-in reads include the entry and exit device and review warnings when Talento
  recorded them. If a line says the device was not recorded, leave it unknown. Employee reads do not
  include those lines.

## Talent

- For skills and competency work, inspect the existing framework and job categories before changing
  targets or scales.
- Writing a survey, choosing who receives it, and turning it on are in [surveys.md](surveys.md).
- Writing a performance evaluation, choosing who is evaluated and who evaluates, and turning it on are in [evaluations.md](evaluations.md).
- Evaluation and survey results may be incomplete when responses are missing. Say what population the
  result covers.
- Recruitment steps can trigger candidate communication. If Talento previews a move or a new
  candidate placed on a notifying step, present that consequence and confirm only after the user agrees.
- Adding a candidate by hand places them on a pipeline step of a job offer. Name and email are
  required. The first step is used when no step is named.
- Candidate skills are catalog skills recorded on that person, with an obtained date and optional
  notes. Add, update, and remove them by skill name. A detailed candidate listing shows each entry.
- `talento projects list` lists the projects the caller can see. There is no separate get command.
  Pass `--id` or `--response-format detailed` to read one. Archived projects stay hidden unless
  `--status` includes `archived`. A name of 2 characters or fewer does not filter the list.
- `talento projects create` and `talento projects update` save immediately. Name is required on
  create; the caller becomes the creator. On update, prefer `--find-by-name`. Only passed fields
  change. A blank `--description` or `--end-on` clears that field. A blank `--start-on` is ignored.
  `--status archived` archives the project. Tags replace the whole list. Do not pass progress.
  Changing the dates can rewrite the status: an end date in the past becomes archived, and a range
  that includes today becomes active. Several matches save nothing.
- `talento projects delete` returns a preview. Nothing is deleted until `talento action confirm`.
  Deleting the project deletes its task lists, its tasks, and those tasks' comments, assignments,
  and tags. Clock-ins on those tasks stay and lose the task. The project's comments, audience, and
  calendar booking are deleted too. An ambiguous name previews nothing.
- Goal actions are checklists on a goal, not project tasks. List them before adding a duplicate.
- If the user named the project, pass `--project-name` on `talento tasks create-task`. If they did
  not, list projects first. Never ask for an id.
- `talento goals list` scope `mine` is goals the caller is responsible for. A goal handed to
  someone else shows up under that person (`--employee-name`) or in `--scope all`. A detailed row
  names the creator and the responsible person.
- `talento goals create` and `talento goals update` commit on the call. `--responsible-name` assigns
  who is responsible. Admins can assign any active employee who is not external. The current
  responsible, and the creator when they manage that person for goals, can assign themselves and
  people they manage for goals. Prefer the name over `--responsible-id`.
- `talento visibility manage` reads or changes who can see a goal or a project. `--record-type` is
  `goal` or `project`. Prefer `--record-name`. With no add or remove flag, it reads the audience.
  Any add or remove flag updates that audience and leaves every other row. It saves immediately.
  Reading needs access to the record. Changing it needs permission to modify that goal or project.
- Add offices, teams, or people by name with `--add-offices-item`, `--add-teams-item`, and
  `--add-employees-item`. Remove them the same way. `--add-roles-item` takes `all_reportees`,
  `direct_reportees`, `team_reportees`, `office_reportees`, `team_colleagues`, `office_colleagues`,
  or `company_colleagues`. `--add-company` shares the record with the whole company. Use it only
  when the user asked for everyone.
- A task is seen by whoever can see its project. Pass the project. The person responsible for a
  goal cannot be removed. An unknown or ambiguous name saves nothing, including the other names in
  that call.
- Change a survey audience with `talento surveys update`, and an evaluation audience with
  `talento evaluations update`. Those commands replace the whole audience. Sales invoices stay on
  the invoice commands.
- `talento messages create` posts a discussion message on any accessible record (`chat_room`,
  `article`, `idea`, `assignment`, `boarding_action`, `candidate`, `customer`, `goal`, `opportunity`,
  `project`, `task`, or `training_need`). Use `talento goals status-update` for goal progress
  reports and `talento crm comment-create` for CRM comments.
- Courses, categories, contributors, approvals, training events, participants, annual training
  plans, items, and reviews are in [trainings.md](trainings.md).
- Meeting question templates are reusable 1:1 and hiring-interview prompts, not surveys. List them
  before creating a duplicate set. Deleting a template fails while it still has questions.
- Onboarding actions that require approval are not complete merely because an update request persisted.

## Useful management reads

Surface pending approvals, unstaffed or conflicting schedules, goals at risk, missing evaluation
responses, recruiting bottlenecks, and onboarding actions waiting on someone. Support the insight with
Talento's returned counts and scope rather than reconstructing totals.
