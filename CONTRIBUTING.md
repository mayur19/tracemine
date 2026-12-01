# Contributing to Tracemine

Thanks for helping out. A few ground rules keep the project healthy:

* **Standard library only.** The Go module has no third-party dependencies
  and should stay that way. The web interface depends only on the TypeScript
  compiler.
* **One task per change.** Reference the task ID (for example `T-401`) in
  your commit message, and tick it off in `docs/tasks/TASKS.md`.
* **Tests first.** Each task lists the tests that prove it. Add them with the
  change. Reference values for rediscovery and alignment fixtures must be
  checked by hand or by the exhaustive checker, never copied from the code
  under test.
* **Generated data only.** Do not commit real event logs.
* **Conventional commits:** `feat:`, `fix:`, `test:`, `docs:`, `perf:`,
  `refactor:`, `chore:`.
