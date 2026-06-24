# Agent Instructions

This repository uses:

- **bd (Beads)** for issue tracking
- **Serena** for code navigation, symbol search, and refactoring
- **RTK AI** for repository understanding, planning, and implementation assistance

---

## Startup Checklist

Before making any code changes:

```bash
bd onboard
```

Review available work:

```bash
bd ready
bd show <issue-id>
```

Claim work:

```bash
bd update <issue-id> --status in_progress
```

---

## Development Workflow

### 1. Understand Before Editing

Always inspect the codebase before making changes.

Preferred order:

1. Use Serena to locate symbols, references, implementations, and call chains.
2. Use RTK AI to understand architecture and generate implementation plans.
3. Read the affected files completely before editing.
4. Make the smallest safe change that satisfies the issue.

Avoid blind text searching when Serena can provide symbol-level navigation.

---

## Serena Usage

Use Serena for:

- Find symbol definitions
- Find references
- Rename symbols
- Refactoring
- Code navigation
- Dependency tracing

Examples:

- Find implementation of a service method
- Trace call hierarchy
- Find all usages before modifying APIs
- Rename symbols safely

Always inspect references before changing public interfaces.

---

## RTK AI Usage

Use RTK AI for:

- Understanding repository architecture
- Generating implementation plans
- Impact analysis
- Reviewing large code changes
- Identifying missing edge cases

Before implementing non-trivial work:

1. Ask RTK AI to analyze the problem.
2. Produce a concise implementation plan.
3. Execute the plan.
4. Re-run analysis after implementation if necessary.

---

## Quality Gates

If code changes were made:

Run all relevant checks:

```bash
npm test
npm run lint
npm run build
```

Or the equivalent project commands.

Fix failures before completing work.

---

## Landing the Plane (Mandatory)

When ending a work session:

### 1. File Follow-Up Work

Create issues for unfinished work.

### 2. Run Quality Gates

Run tests, linters, and builds.

### 3. Update Issue Status

```bash
bd close <issue-id>
```

or update progress appropriately.

### 4. Sync and Push

```bash
git pull --rebase
bd sync
git push
```

### 5. Verify

```bash
git status
```

Repository must be clean and synchronized.

### 6. Cleanup

- Remove temporary files
- Remove unused branches
- Clear stashes

### 7. Handoff

Document:

- What was completed
- Remaining work
- Risks and follow-ups

---

## Important Rules

- Understand before editing.
- Prefer Serena over manual searching.
- Use RTK AI for planning and impact analysis.
- Do not leave failing tests.
- Do not leave uncommitted changes.
- Do not finish work without pushing.
- Keep changes minimal and focused.
