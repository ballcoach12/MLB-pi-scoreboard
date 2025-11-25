# Quickstart: Phase 1 Contract Documentation System

**Date**: November 18, 2025  
**Version**: 1.0  
**Prerequisites**: Existing MLB scoreboard project with speckit toolchain

## Overview

This guide provides setup instructions and usage examples for the Phase 1 Contract Documentation System. The system automates the creation, validation, and maintenance of contract documents across all MLB scoreboard features.

## Installation

### Prerequisites

Ensure you have the following installed:

- Go 1.21+ (for interface validation)
- Bash shell (for automation scripts)
- Git (for version control integration)
- Text editor with Markdown support

### Setup Steps

1. **Verify existing speckit infrastructure**:

   ```bash
   # Check that speckit directories exist
   ls -la .specify/scripts/bash/
   ls -la .specify/templates/
   ```

2. **Create contract validation scripts** (will be created in implementation):

   ```bash
   # Validation script locations
   .specify/scripts/bash/validate-contracts.sh
   .specify/scripts/bash/generate-contracts.sh
   .specify/scripts/bash/audit-contracts.sh
   ```

3. **Set up contract templates** (will be created in implementation):

   ```bash
   # Template locations
   .specify/templates/contracts/api-contracts-template.md
   .specify/templates/contracts/service-interfaces-template.md
   .specify/templates/validation/contract-checklist.md
   ```

## Basic Usage

### Audit Existing Contracts

Check which features are missing contract documentation:

```bash
# Audit all features for contract completeness
./.specify/scripts/bash/audit-contracts.sh

# Audit a specific feature
./.specify/scripts/bash/audit-contracts.sh --feature 003-off-season-mode
```

**Expected Output**:

```
Contract Audit Report - November 18, 2025
==========================================

Features Analyzed: 6
Complete: 2 (001-mlb-led-scoreboard, 002-demo-mode)
Partial: 2 (005-web-interface, 006-ebitengine-wasm-renderer)
Missing: 2 (003-off-season-mode, 004-player-stats-mode)

Missing Contracts:
- 003-off-season-mode: api-contracts.md, service-interfaces.md
- 004-player-stats-mode: api-contracts.md, service-interfaces.md
- 005-web-interface: service-interfaces.md

Overall Completion: 67%
```

### Generate Missing Contracts

Create missing contract documents using templates:

```bash
# Generate all missing contracts
./.specify/scripts/bash/generate-contracts.sh --all

# Generate contracts for a specific feature
./.specify/scripts/bash/generate-contracts.sh --feature 003-off-season-mode

# Generate a specific contract type
./.specify/scripts/bash/generate-contracts.sh --feature 003-off-season-mode --type api-contracts
```

**Expected Output**:

```
Generating contracts for feature: 003-off-season-mode
====================================================

✓ Created: specs/003-off-season-mode/contracts/api-contracts.md (15.2KB)
✓ Created: specs/003-off-season-mode/contracts/service-interfaces.md (28.1KB)

Generation completed successfully.
Contract templates populated with feature-specific content.
```

### Validate Contract Documents

Verify contract documents meet project standards:

```bash
# Validate all contract documents
./.specify/scripts/bash/validate-contracts.sh

# Validate contracts for a specific feature
./.specify/scripts/bash/validate-contracts.sh --feature 005-web-interface

# Validate with detailed output
./.specify/scripts/bash/validate-contracts.sh --verbose
```

**Expected Output**:

```
Contract Validation Report - November 18, 2025
==============================================

Documents Validated: 12
Valid: 10
Issues Found: 2

Validation Issues:
- specs/005-web-interface/contracts/api-contracts.md:
  * Missing section: "Error Contract Standards"
  * Incomplete cross-references to service interfaces

- specs/003-off-season-mode/contracts/service-interfaces.md:
  * Missing Go interface definitions for ScheduleDetectionService

Overall Validation Score: 83%
```

## Advanced Usage

### Custom Contract Generation

Generate contracts with custom variables:

```bash
# Generate with feature-specific variables
./.specify/scripts/bash/generate-contracts.sh \
  --feature 003-off-season-mode \
  --type api-contracts \
  --var "service_name=Off-Season Content Service" \
  --var "api_version=v1" \
  --var "author=$(git config user.name)"
```

### Template Customization

Create feature-specific contract templates:

```bash
# Copy base template for customization
cp .specify/templates/contracts/api-contracts-template.md \
   .specify/templates/contracts/api-contracts-custom.md

# Use custom template
./.specify/scripts/bash/generate-contracts.sh \
  --feature 004-player-stats-mode \
  --template .specify/templates/contracts/api-contracts-custom.md
```

### Validation Rule Configuration

Configure custom validation rules in `.specify/config/validation-rules.json`:

```json
{
  "contract_types": {
    "api-contracts": {
      "required_sections": [
        "Overview",
        "External API Contracts", 
        "Internal Service Interfaces",
        "Message Contracts",
        "Error Contract Standards"
      ],
      "validation_rules": [
        {
          "rule_name": "go_interface_syntax",
          "severity": "error",
          "description": "Go interface definitions must have valid syntax"
        }
      ]
    }
  }
}
```

## Integration with Development Workflow

### Pre-commit Hook

Add contract validation to pre-commit hooks:

```bash
# In .git/hooks/pre-commit
#!/bin/bash
echo "Validating contract documents..."
./.specify/scripts/bash/validate-contracts.sh --quiet
if [ $? -ne 0 ]; then
    echo "Contract validation failed. Please fix issues before committing."
    exit 1
fi
```

### CI/CD Integration

Add to your CI pipeline (GitHub Actions example):

```yaml
# .github/workflows/contract-validation.yml
name: Contract Validation
on: [push, pull_request]
jobs:
  validate-contracts:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - name: Validate Contracts
        run: |
          ./.specify/scripts/bash/validate-contracts.sh
          ./.specify/scripts/bash/audit-contracts.sh --format json > contract-audit.json
      - name: Upload Audit Results
        uses: actions/upload-artifact@v3
        with:
          name: contract-audit
          path: contract-audit.json
```

### IDE Integration

Configure VS Code for contract development:

```json
// .vscode/settings.json
{
  "markdown.validate.enabled": true,
  "markdown.validate.fileLinks.enabled": true,
  "files.associations": {
    "**/.specify/templates/contracts/*.md": "markdown"
  },
  "markdown.preview.breaks": true
}
```

## Contract Document Structure

### API Contracts Template Structure

```markdown
# API Contracts: [Feature Name]

**Date**: [Date]
**Phase**: 1 - API Contract Design

## Overview
[Feature description and scope]

## External API Contracts
[Third-party API integrations]

## Internal Service Interfaces  
[Go interface definitions]

## Message Contracts
[Inter-service communication]

## Error Contract Standards
[Error handling patterns]

## Contract Versioning
[Version management approach]

## Testing Contracts
[Mock interfaces and test patterns]
```

### Service Interfaces Template Structure

```markdown
# Service Interfaces: [Feature Name]

**Date**: [Date] 
**Phase**: 1 - Service Interface Design

## Overview
[Interface design principles]

## Core Service Interfaces
[Primary service definitions]

## Dependency Injection Container
[DI patterns and lifecycle]

## Service Implementation Patterns
[Implementation guidelines]

## Conclusion
[Interface summary and integration notes]
```

## Troubleshooting

### Common Issues

1. **"Template not found" error**:

   ```bash
   # Verify template exists
   ls -la .specify/templates/contracts/
   
   # Use absolute path
   ./.specify/scripts/bash/generate-contracts.sh \
     --template $(pwd)/.specify/templates/contracts/api-contracts-template.md
   ```

2. **"Permission denied" on scripts**:

   ```bash
   # Make scripts executable
   chmod +x .specify/scripts/bash/*.sh
   ```

3. **"Go interface validation failed"**:

   ```bash
   # Check Go syntax
   go fmt -e specs/*/contracts/*.md
   
   # Validate interfaces separately
   ./.specify/scripts/bash/validate-go-interfaces.sh
   ```

### Validation Failures

- **Missing sections**: Add required sections using template structure
- **Broken references**: Verify all referenced types and services exist
- **Format issues**: Use markdown linting tools to fix formatting
- **Cross-references**: Ensure consistency between related contract documents

## Best Practices

### Contract Development

1. **Start with templates**: Always use established templates as starting points
2. **Follow naming conventions**: Use consistent interface and type naming
3. **Include examples**: Provide usage examples for all interfaces
4. **Document error cases**: Specify error handling for all operations
5. **Version everything**: Include version information in all contracts

### Template Management

1. **Keep templates updated**: Regularly update templates based on lessons learned
2. **Test template changes**: Validate template changes don't break generation
3. **Document variables**: Clearly document all template variables
4. **Maintain examples**: Keep example contracts updated with template changes

### Validation and Quality

1. **Run validation frequently**: Validate contracts during development
2. **Fix issues promptly**: Address validation issues before they accumulate
3. **Review cross-references**: Ensure contracts remain consistent across features
4. **Monitor completion**: Track contract completion across all features

## Getting Help

- **Documentation**: See `specs/007-phase-1-contracts/` for detailed specifications
- **Examples**: Reference `specs/001-mlb-led-scoreboard/contracts/` and `specs/002-demo-mode/contracts/`
- **Scripts**: Check `.specify/scripts/bash/` for available automation tools
- **Templates**: Review `.specify/templates/contracts/` for template structure

This quickstart guide provides the foundation for using the Phase 1 Contract Documentation System effectively. The system automates contract management while maintaining consistency with established project patterns.
