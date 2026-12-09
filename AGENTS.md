# Project Conventions

## CLI Interaction

- Prefer automatic detection over asking the user.
- Ask only when detection fails or the result is ambiguous.
- Present multi-option selections as numbered choices such as `1`, `2`, and `3`.
- Accept the user's option number directly; do not require words such as `yes` or `no` for multi-option selection.
- When a safe default exists, show it as the default option.
- Binary confirmations may still use `y/n`, but selecting a concrete object or environment must use numbered options.
- In non-interactive environments, fail with an actionable message instead of waiting for input.
