# Contributing to epos

Issues and pull requests are welcome. File a reproducible issue first for changes to the ticket model, CLI contract, or migration strategy. Keep the compatibility goals in [IMPLEMENTATION_PLAN.md](IMPLEMENTATION_PLAN.md) intact.

## Local development

Use Go 1.26.2 or newer and [just](https://github.com/casey/just). CI uses a patched Go 1.26 compiler. In a clone of the repository:

```bash
just setup
just check
```

The development tools are pinned in `tools.mod`. `just check` runs formatting, vet, lint, build, module consistency, workflow lint, installer checks, tests including race detection, and vulnerability scanning. Secret and semantic scans also run when their optional local tools are installed. GitHub CI runs the checked-in workflows.

Include focused regression tests for behavior changes, and update the CLI documentation or changelog when relevant. Avoid unrelated formatting changes or dependency churn.

For security-sensitive reports, see [SECURITY.md](SECURITY.md).
