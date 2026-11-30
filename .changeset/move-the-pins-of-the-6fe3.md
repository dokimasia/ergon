---
"go.dokimi.dev/ergon": none
"go.dokimi.dev/ergon/lang/csharp": patch
"go.dokimi.dev/ergon/lang/go": patch
"go.dokimi.dev/ergon/lang/java": patch
"go.dokimi.dev/ergon/lang/javascript": patch
"go.dokimi.dev/ergon/lang/kotlin": none
"go.dokimi.dev/ergon/lang/php": patch
"go.dokimi.dev/ergon/lang/python": patch
"go.dokimi.dev/ergon/lang/rust": patch
"go.dokimi.dev/ergon/lang/terraform": patch
"go.dokimi.dev/ergon/lang/typescript": none
"go.dokimi.dev/ergon/service": patch
---

Move the pins of the baseline to their newest releases.

- `common.tools.rumdl` from 0.3.0 to 0.3.5
- `github.ci.actions.codeql` from v4.39.1 to v4.39.4
- `github.ci.actions.dependency-review` from v5.0.0 to v5.0.1
- `github.ci.actions.scorecard` from v2.5.0 to v2.6.0
- `github.ci.actions.create-github-app-token` from v3.3.0 to v3.4.0
- `csharp.ci.actions.setup-dotnet` from v6.0.0 to v6.1.0
- `jvm.tools.osv-scanner` from 2.7.0 to 2.7.1
- `jvm.ci.actions.setup-java` from v6.1.0 to v6.3.0
- `java.tools.pmd` from 7.28.0 to 7.29.0
- `php.tools.phpstan` from 2.3.1 to 2.3.7
- `php.tools.phpstan-strict-rules` from 2.1.0 to 2.1.2
- `php.tools.php-cs-fixer` from 3.95.27 to 3.95.32
- `js.tools.biome` from 2.6.2 to 2.6.8
- `js.tools.npm` from 12.2.1 to 12.2.3
- `js.ci.actions.setup-pnpm` from v3.1.1 to v3.2.0
- `go.tools.govulncheck` from v1.9.0 to v1.10.0
- `go.tools.benchstat` from v0.0.0-20261009192801-be2c69fb417e to v0.0.0-20261117185222-4febdb082b2c
- `go.tools.goreleaser` from 2.19.0 to 2.20.3
- `go.tools.syft` from 1.55.0 to 1.57.2
- `go.tools.upx` from 5.2.1 to 5.3.0
- `go.tools.zig` from 0.17.0 to 0.17.1
- `go.lint.analyzers` from v0.2.0 to v0.3.0
- `go.ci.actions.setup-go` from v7.0.0 to v7.1.0
- `python.tools.uv` from 0.13.5 to 0.13.9
- `python.tools.ruff` from 0.17.1 to 0.17.6
- `python.tools.mypy` from 2.4.0 to 2.4.1
- `python.tools.pytest` from 9.1.1 to 9.2.0
- `rust.tools.cargo-audit` from 0.22.2 to 0.23.0
- `rust.tools.cargo-llvm-cov` from 0.9.1 to 0.9.2
- `rust.tools.cargo-hack` from 0.6.45 to 0.6.46
- `rust.ci.actions.setup-rust-toolchain` from v2.0.0 to v2.0.1
- `terraform.tools.tflint` from 0.64.0 to 0.66.0
- `terraform.tools.tflint-ruleset-aws` from 0.49.0 to 0.50.0
- `terraform.tools.tflint-ruleset-azurerm` from 0.32.0 to 0.33.0
- `terraform.tools.tflint-ruleset-google` from 0.40.0 to 0.41.0
- `terraform.tools.terraform-docs` from 0.24.0 to 0.25.1
- `terraform.tools.uv` from 0.13.5 to 0.13.9
- `terraform.tools.checkov` from 3.3.30 to 3.4.7
