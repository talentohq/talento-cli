# Finance workflows

Keep the two sides separate:

- Sales: customer -> sales invoice.
- Purchasing: provider -> purchase order and/or purchase invoice.
- Catalogue items are reusable records, not document lines or providers.

## Documents and money

- Resolve the customer/provider and inspect existing drafts before creating another document.
- `talento invoices list` includes draft, sent, rectified, and cancelled invoices unless `--status`
  names one of those.
- A won opportunity becomes a draft sales invoice through `talento opportunities convert-to-invoice`.
  Use that command when the deal should be invoiced.
- Pass line data exactly through the command schema. Do not calculate tax, discounts, withholdings,
  totals, or legal status yourself; use Talento's preview/result.
- `talento purchases create-purchase-invoice` accepts either `--total` alone or `--lines` (one VAT
  breakdown line per rate; when `--lines` is passed, Talento calculates the total), plus
  `--invoice-number` and `--purchase-regime` (`domestic`, `reverse_charge`, `intra_eu`, `import`,
  `exempt`). `edit-purchase-invoice` also accepts `--invoice-number` and `--purchase-regime`.
- Customers, providers, and sales invoices accept `--preferred-payment-method` (`bank_transfer` or
  `credit_card`); customers and providers also accept `--payment-terms-days`,
  `--payment-request-day`, and `--payment-notes`. Omitting `--preferred-payment-method` on an invoice
  copies the customer's preference.
- `talento reports accounting` reads the accounting ledger (read-only): `income_statement`,
  `balance_sheet`, `vat_summary`, or `account_balance` (requires digit-prefix `--account-code`).
  Dates default to the current calendar year up to today; pass `--entity-name` when the account has
  several legal companies.
- Invoice sending is available only if the live command exists. Because it communicates outside the
  company, carefully present any preview and confirm only with explicit authorization.
- Purchase-order transitions and purchase-invoice updates must preserve the lifecycle returned by
  Talento. A submission for approval is not approval; a recorded paid date is not a bank transfer.
- If tax identifiers, legal requirements, module access, or permissions block the operation, report
  the server error and the required human next step. Do not weaken the request or substitute another
  company record.

For receivables/payables analysis, use server totals and due dates and disclose truncation. Never infer
cash movement from a document state alone.
