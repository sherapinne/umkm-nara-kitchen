# Agent Instructions

Follow these rules on every task in this repository.

## Mandatory project specifications

Read and follow every normative Markdown specification in the root directory except `README.md`:

- [PRD.md](PRD.md): product scope, roles and permissions, authentication, business workflows, functional requirements, acceptance criteria, technology stack, and project structure.
- [DATABASE.md](DATABASE.md): Authoritative PostgreSQL 17 schema, table definitions, relationships, constraints, indexes, and data-integrity rules.
- [DESIGN.md](DESIGN.md): Project visual direction, Bootstrap 5.3 foundation, page layouts, responsive behavior, typography, colors, and component styling.
- [WEBSITE-GUIDELINES.md](WEBSITE-GUIDELINES.md): interface language, validation and error placement, working controls, demo-data transparency, and code/comment quality.
- [README.md](README.md): project overview, setup information, directory structure, and documentation.

For Go coding style, `http.ServeMux` route registration, and `html/template` composition patterns, refer to `references/go-class/` as a structural reference while following the rules in `PRD.md` and `DESIGN.md`.

## Strict restrictions

1. **Never access .env**. Do not read, open, search, print, edit, or delete `.env` unless the user explicitly tells you to in the current request. Use `.env.example` when checking expected environment variable names.
2. **Never make unrequested changes**. Stay strictly within the user's request. If a request is unclear, lacks detail, conflicts with `PRD.md`, `DESIGN.md`, `WEBSITE-GUIDELINES.md`, or `DATABASE.md`, or risks harming or breaking the project, stop, propose a solution first, and wait for the user's agreement before making changes.
3. **Propagate configuration and structural changes**. Whenever the user requests changes to critical configurations or project structures (such as database schema, directory layout, environment keys, or Docker config), update every file referencing the old setup and update the affected `.md` files (`PRD.md`, `DATABASE.md`, `DESIGN.md`, `WEBSITE-GUIDELINES.md`, `README.md`) as needed.
4. **Never invent or bypass business constraints**. Preserve: server-side role checks for `pelanggan`, `kasir`, and `owner`, with no application access for produksi; server-side calculation of prices and totals;
duplicate protection through `idempotency_key`; the allowed order status transitions, `LUNAS` before `SELESAI`, and a reason for cancellation; the `harga_satuan` snapshot on every order line; no hard deletion of orders or menu items, and deactivation of raw materials; non-negative stock and the append-only stock ledger; `ON DELETE RESTRICT` schema integrity.

## Response style

Keep responses straightforward, clear, and directly aligned with the user's instructions. Do not add unnecessary commentary, extra explanations, or unsolicited recaps of product rules or website specifications; focus only on what the user asked for.

## Mandatory skill usage

Always load and apply **Antislop** skills along with any domain-specific skills in .agents/skills/ that match the task before making edits. If a listed skill is not available, tell the user.

- Every task (mandatory): Read and apply the relevant `Antislop` skills (antislop plus the domain-specific `antislop-*` skill below).
- UI, layout, CSS, HTML, or frontend preview changes: Load `antislop`, `antislop-ui`, `antislop-human`, and `antislop-layoutmobile` (plus redesign-existing-projects or minimalist-ui when relevant), and follow `DESIGN.md` for visual direction.
- Documentation, copywriting, or interface text: Load `antislop-copywriting` and `humanizer`, and apply `WEBSITE-GUIDELINES.md`.
- Code edits, refactoring, or comment cleanup: Load `antislop-code`, `code-simplification`, and `source-driven-development` when verifying Go, PostgreSQL, or Bootstrap APIs.
- Debugging, build errors, or test work: Load `debugging-and-error-recovery` and `test-driven-development`.
