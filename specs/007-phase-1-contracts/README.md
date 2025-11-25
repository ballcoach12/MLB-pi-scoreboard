# Contract Documentation System (Feature 007)

The **Contract Documentation System** is a comprehensive tooling suite designed to manage, validate, and standardize API contracts and service interfaces across the MLB Scoreboard project.

## 🚀 Quick Start

### 1. Generate Contracts for a New Feature

If you have a new feature directory (e.g., `specs/008-new-feature`), you can generate the initial contract structure:

```bash
./.specify/scripts/bash/generate-contracts.sh specs/008-new-feature
```

This will create:
- `specs/008-new-feature/contracts/api-contracts.md`
- `specs/008-new-feature/contracts/service-interfaces.md`

### 2. Validate Contracts

To check if your contracts meet the project standards (structure, syntax, references):

```bash
./.specify/scripts/bash/validate-contracts.sh specs/008-new-feature
```

### 3. Audit All Contracts

To run a full audit across the entire codebase:

```bash
./.specify/scripts/bash/audit-contracts.sh
```

## 📂 Directory Structure

The tooling is located in the `.specify/` directory:

- **`.specify/scripts/bash/`**: Core automation scripts.
  - `generate-contracts.sh`: Creates new contract files from templates.
  - `validate-contracts.sh`: Orchestrates validation checks.
  - `audit-contracts.sh`: Generates a system-wide report.
  - `format-report.sh`: Checks for formatting compliance.
  - `suggest-fixes.sh`: Suggests fixes for validation errors.
- **`.specify/templates/contracts/`**: Markdown templates.
  - `api-contracts-template.md`: Template for API definitions.
  - `service-interfaces-template.md`: Template for Go interfaces.
- **`.specify/scripts/go/`**: Go-based tools.
  - `validate_interfaces.go`: Parses Go code blocks to check syntax.

## 📏 Standards & Compliance

All contracts must adhere to the following standards:

1.  **Metadata Headers**: Every file must start with:
    ```markdown
    **Date**: YYYY-MM-DD
    **Phase**: 1 - ...
    **Status**: Draft/Complete
    ```
2.  **Section Ordering**:
    - Overview
    - Service Interfaces / API Endpoints
    - Data Models
    - Error Handling
3.  **Go Syntax**: All Go code blocks must be syntactically valid.
4.  **References**: All local links must point to existing files.

## 🛠️ Troubleshooting

If validation fails:

1.  Run `./.specify/scripts/bash/suggest-fixes.sh <feature-dir>` for specific advice.
2.  Check the `contract-audit-report.md` for detailed error logs.
3.  Ensure you are using the latest templates.

## 🔄 Workflow Integration

- **Pre-Commit**: Run `validate-contracts.sh` before committing changes.
- **CI/CD**: The `audit-contracts.sh` script is designed to run in CI pipelines (returns non-zero exit code on failure).
