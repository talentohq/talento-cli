# Sales and CRM workflows

Keep these entities distinct: customer (company), contact (person at that company), lead (unqualified
prospect), opportunity (deal), employee (Talento user), customer stage, and opportunity stage.

## Reliable workflow

1. Resolve the customer/contact/lead/opportunity by name.
2. If several match, ask with business context; never select by guess.
3. Read the record before an update or stage transition.
4. Run the generated customer, contact, lead, opportunity, or CRM command.
5. Follow the returned write state. Lead conversion or another consequential operation may preview;
   ordinary edits may commit. The result, not the tool name, decides.

Commercial actions attach according to the live schema. Do not force a customer name into a contact
field or invent a relationship that Talento did not return.

Lead custom-field observations are append-only history on a tracked field. Recording an observation
does not edit the field definition; editing the definition is a separate CRM settings command. Prefer
`field_uuid` from a previous listing when a field name is ambiguous.

Useful analysis includes stalled opportunities, neglected accounts, overdue next actions, and pipeline
coverage. Use returned expected/actual amounts and dates; identify incomplete or truncated reads.

## Pipeline, qualification, and catalogues

- Qualify a lead with `talento leads qualify`. Disqualify with `talento leads disqualify` and the
  reason the command requires. Qualification does not convert the lead.
- A contact belongs to a customer or a provider. Pass the company the user named.
- `talento contacts list`, `talento leads list`, and `talento opportunities list` accept
  `--custom-field-filters` and `--custom-field-sort` for tracked scalar custom fields (boolean,
  date, time, datetime, string, text, number, currency). Always pass the Field UUID from
  `talento crm list-crm-custom-fields`, not the integer ID. Currency filters other than `blank` or
  `present` require `currency_code`.
- Opportunity lists accept owner, rotting, and expected-close filters. Create and update accept an
  owner, a contact at the customer (`--contact-name` / `--contact-id`, or `--clear-contact` on
  update), and product lines. The deal calculates totals.
- Customers and providers accept payment preferences (`--preferred-payment-method`,
  `--payment-terms-days`, `--payment-request-day`, `--payment-notes`).
- `talento opportunities convert-to-invoice` turns a won opportunity into a draft sales invoice
  after a preview. Use that command when the deal should be invoiced.
- `talento crm dashboard` briefs overview, pipeline, or performance from the figures Talento returns.
- Comments are `talento crm comments` and `talento crm comment-create`.
- Stage, source, category, closing-factor, and automation catalogues are settings commands. List
  the catalogue before creating a duplicate. Creates and edits of those catalogues commit
  immediately, except automation rules, which preview. Deletes preview. The returned state decides.
