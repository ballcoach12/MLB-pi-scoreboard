# API Contracts: Phase 1 Contract Documentation System

**Date**: November 18, 2025
**Phase**: 1 - API Contract Design
**Status**: Phase 1 Contract Design Complete

## Overview

This document defines the API contracts and service interfaces for the Phase 1 Contract Documentation System. The system provides tooling and automation for completing missing contract documentation across all MLB scoreboard features, ensuring consistent integration patterns and reliable service boundaries.

## API Endpoints

This system exposes its functionality through Go interfaces rather than HTTP endpoints. The following interfaces define the primary API surface.

### Contract Auditor Service

```go
// ContractAuditorService analyzes feature specifications for contract completeness
type ContractAuditorService interface {
    // AuditFeature analyzes a single feature for contract completeness
    AuditFeature(ctx context.Context, featurePath string) (AuditResult, error)

    // AuditAllFeatures scans all features in the specs directory
    AuditAllFeatures(ctx context.Context, specsDir string) ([]AuditResult, error)

    // ValidateContracts runs validation rules against existing contracts
    ValidateContracts(ctx context.Context, contractPaths []string) (ValidationReport, error)

    // HealthCheck verifies service functionality
    HealthCheck(ctx context.Context) error
}

// AuditResult contains the completeness analysis for a single feature
type AuditResult struct {
    FeatureName     string             `json:"feature_name"`
    FeaturePath     string             `json:"feature_path"`
    ContractsPath   string             `json:"contracts_path"`
    RequiredTypes   []string           `json:"required_types"`
    PresentTypes    []string           `json:"present_types"`
    MissingTypes    []string           `json:"missing_types"`
    CompletionScore float64            `json:"completion_score"`
    ValidationIssues []ValidationIssue `json:"validation_issues"`
    LastModified    time.Time          `json:"last_modified"`
}

// ValidationReport aggregates validation results across multiple contracts
type ValidationReport struct {
    TotalContracts   int                 `json:"total_contracts"`
    ValidContracts   int                 `json:"valid_contracts"`
    InvalidContracts int                 `json:"invalid_contracts"`
    Issues          []ValidationIssue   `json:"issues"`
    Summary         ValidationSummary   `json:"summary"`
    GeneratedAt     time.Time           `json:"generated_at"`
}
```

### Contract Generator Service

```go
// ContractGeneratorService creates missing contract documents from templates
type ContractGeneratorService interface {
    // GenerateContract creates a contract document from template
    GenerateContract(ctx context.Context, request GenerationRequest) (GenerationResult, error)

    // GenerateMissingContracts creates all missing contracts for a feature
    GenerateMissingContracts(ctx context.Context, featurePath string) ([]GenerationResult, error)

    // ListAvailableTemplates returns available contract templates
    ListAvailableTemplates(ctx context.Context) ([]TemplateInfo, error)

    // ValidateTemplate checks template structure and completeness
    ValidateTemplate(ctx context.Context, templatePath string) (TemplateValidation, error)
}

// GenerationRequest specifies contract generation parameters
type GenerationRequest struct {
    FeaturePath    string            `json:"feature_path"`
    ContractType   string            `json:"contract_type"`
    TemplatePath   string            `json:"template_path"`
    Variables      map[string]string `json:"variables"`
    OutputPath     string            `json:"output_path"`
    OverwriteExisting bool           `json:"overwrite_existing"`
}

// GenerationResult contains the outcome of contract generation
type GenerationResult struct {
    ContractPath   string    `json:"contract_path"`
    ContractType   string    `json:"contract_type"`
    Success        bool      `json:"success"`
    BytesWritten   int64     `json:"bytes_written"`
    ErrorMessage   string    `json:"error_message,omitempty"`
    GeneratedAt    time.Time `json:"generated_at"`
}
```

### Contract Validator Service

```go
// ContractValidatorService validates contract documents against rules and templates
type ContractValidatorService interface {
    // ValidateContract validates a single contract document
    ValidateContract(ctx context.Context, contractPath string) (ContractValidation, error)

    // ValidateAgainstTemplate validates contract against its template
    ValidateAgainstTemplate(ctx context.Context, contractPath, templatePath string) (TemplateCompliance, error)

    // ValidateCrossReferences checks inter-contract references
    ValidateCrossReferences(ctx context.Context, contractPaths []string) (ReferenceValidation, error)

    // GetValidationRules returns applicable validation rules for contract type
    GetValidationRules(ctx context.Context, contractType string) ([]ValidationRule, error)
}

// ContractValidation contains validation results for a single contract
type ContractValidation struct {
    ContractPath     string             `json:"contract_path"`
    ContractType     string             `json:"contract_type"`
    IsValid          bool               `json:"is_valid"`
    Score            float64            `json:"score"`
    Issues           []ValidationIssue  `json:"issues"`
    MissingSections  []string           `json:"missing_sections"`
    BrokenReferences []string           `json:"broken_references"`
    ValidatedAt      time.Time          `json:"validated_at"`
}
```

### Template Manager Service

```go
// TemplateManagerService manages contract templates and template operations
type TemplateManagerService interface {
    // LoadTemplate loads and parses a contract template
    LoadTemplate(ctx context.Context, templatePath string) (ContractTemplate, error)

    // UpdateTemplate modifies an existing template
    UpdateTemplate(ctx context.Context, templatePath string, updates TemplateUpdates) error

    // CreateTemplate creates a new contract template
    CreateTemplate(ctx context.Context, template ContractTemplate) error

    // ListTemplates returns all available contract templates
    ListTemplates(ctx context.Context) ([]TemplateInfo, error)

    // ValidateTemplateStructure validates template format and completeness
    ValidateTemplateStructure(ctx context.Context, template ContractTemplate) (TemplateValidation, error)
}

// ContractTemplate represents a template for generating contract documents
type ContractTemplate struct {
    Name             string              `json:"name"`
    Type             string              `json:"type"`
    Version          string              `json:"version"`
    Description      string              `json:"description"`
    RequiredSections []string            `json:"required_sections"`
    OptionalSections []string            `json:"optional_sections"`
    Variables        []TemplateVariable  `json:"variables"`
    Content          string              `json:"content"`
    Examples         []string            `json:"examples"`
    CreatedAt        time.Time           `json:"created_at"`
    UpdatedAt        time.Time           `json:"updated_at"`
}
```

## Message Contracts

### Contract Processing Messages

```go
// ContractProcessingEvent represents events in the contract processing pipeline
type ContractProcessingEvent struct {
    EventID     string                 `json:"event_id"`
    EventType   string                 `json:"event_type"` // audit, generate, validate
    FeatureName string                 `json:"feature_name"`
    Timestamp   time.Time              `json:"timestamp"`
    Data        map[string]interface{} `json:"data"`
    Status      string                 `json:"status"` // started, completed, failed
    Error       string                 `json:"error,omitempty"`
}

// AuditCompletedEvent fired when feature audit completes
type AuditCompletedEvent struct {
    ContractProcessingEvent
    Result AuditResult `json:"result"`
}

// GenerationCompletedEvent fired when contract generation completes
type GenerationCompletedEvent struct {
    ContractProcessingEvent
    Results []GenerationResult `json:"results"`
}

// ValidationCompletedEvent fired when contract validation completes
type ValidationCompletedEvent struct {
    ContractProcessingEvent
    Report ValidationReport `json:"report"`
}
```

### Progress Tracking Messages

```go
// ProgressUpdate represents progress in long-running operations
type ProgressUpdate struct {
    OperationID   string    `json:"operation_id"`
    OperationType string    `json:"operation_type"`
    Progress      float64   `json:"progress"` // 0.0 to 1.0
    CurrentStep   string    `json:"current_step"`
    TotalSteps    int       `json:"total_steps"`
    CompletedSteps int      `json:"completed_steps"`
    EstimatedTime *int      `json:"estimated_time,omitempty"` // seconds remaining
    UpdatedAt     time.Time `json:"updated_at"`
}
```

## Error Contract Standards

### Error Types

```go
// ContractSystemError represents errors in the contract documentation system
type ContractSystemError struct {
    Code        string                 `json:"code"`
    Message     string                 `json:"message"`
    Details     string                 `json:"details,omitempty"`
    Timestamp   time.Time              `json:"timestamp"`
    Source      string                 `json:"source"`
    Retryable   bool                   `json:"retryable"`
    Context     map[string]interface{} `json:"context,omitempty"`
    Suggestions []string               `json:"suggestions,omitempty"`
}

// Common error codes
const (
    ErrCodeFeatureNotFound    = "FEATURE_NOT_FOUND"
    ErrCodeContractMissing    = "CONTRACT_MISSING"
    ErrCodeValidationFailed   = "VALIDATION_FAILED"
    ErrCodeTemplateNotFound   = "TEMPLATE_NOT_FOUND"
    ErrCodeGenerationFailed   = "GENERATION_FAILED"
    ErrCodePermissionDenied   = "PERMISSION_DENIED"
    ErrCodeInvalidInput       = "INVALID_INPUT"
    ErrCodeSystemUnavailable  = "SYSTEM_UNAVAILABLE"
)
```

### Error Handling Patterns

```go
// ValidationIssue represents a specific validation problem
type ValidationIssue struct {
    Severity    string    `json:"severity"`    // error, warning, info
    Category    string    `json:"category"`    // structure, content, references, format
    RuleName    string    `json:"rule_name"`
    Description string    `json:"description"`
    Location    string    `json:"location"`    // file path or section reference
    LineNumber  *int      `json:"line_number,omitempty"`
    Suggestion  string    `json:"suggestion"`
    AutoFixable bool      `json:"auto_fixable"`
}
```

## Configuration Contracts

### System Configuration

```go
// ContractSystemConfig defines system-wide configuration
type ContractSystemConfig struct {
    SpecsDirectory        string              `json:"specs_directory"`
    TemplatesDirectory    string              `json:"templates_directory"`
    ScriptsDirectory      string              `json:"scripts_directory"`
    ValidationRules       []ValidationRule    `json:"validation_rules"`
    RequiredContractTypes []string            `json:"required_contract_types"`
    DefaultTemplates      map[string]string   `json:"default_templates"`
    OutputFormats         []string            `json:"output_formats"`
    LogLevel              string              `json:"log_level"`
}

// ValidationRule defines a contract validation rule
type ValidationRule struct {
    RuleName        string   `json:"rule_name"`
    RuleType        string   `json:"rule_type"`
    ApplicableTypes []string `json:"applicable_types"`
    Severity        string   `json:"severity"`
    Description     string   `json:"description"`
    Implementation  string   `json:"implementation"`
    ErrorMessage    string   `json:"error_message"`
    AutoFixable     bool     `json:"auto_fixable"`
}
```

## Contract Versioning

### Version Management

- **Contract Documents**: Follow semantic versioning (MAJOR.MINOR.PATCH)
- **Template Changes**: Backward compatibility maintained for 6 months
- **API Changes**: Version negotiation through Accept headers
- **Schema Evolution**: Additive changes preferred, breaking changes require version bump

### Compatibility Rules

- Major version changes indicate breaking contract changes
- Minor version changes add functionality while maintaining compatibility
- Patch version changes are bug fixes and clarifications only
- All contract documents must specify their version in metadata

## Testing Contracts

### Mock Implementations

```go
// MockContractAuditorService for testing
type MockContractAuditorService struct {
    AuditFeatureFunc       func(ctx context.Context, featurePath string) (AuditResult, error)
    AuditAllFeaturesFunc   func(ctx context.Context, specsDir string) ([]AuditResult, error)
    ValidateContractsFunc  func(ctx context.Context, contractPaths []string) (ValidationReport, error)
}

// MockContractGeneratorService for testing
type MockContractGeneratorService struct {
    GenerateContractFunc        func(ctx context.Context, request GenerationRequest) (GenerationResult, error)
    GenerateMissingContractsFunc func(ctx context.Context, featurePath string) ([]GenerationResult, error)
    ListAvailableTemplatesFunc  func(ctx context.Context) ([]TemplateInfo, error)
}
```

### Contract Testing Framework

```go
// ContractTestSuite defines tests for contract compliance
type ContractTestSuite interface {
    // TestContractCompleteness validates all required contracts exist
    TestContractCompleteness(featurePath string) error

    // TestContractValidation validates contract documents pass all rules
    TestContractValidation(contractPath string) error

    // TestTemplateCompliance validates contract follows template structure
    TestTemplateCompliance(contractPath, templatePath string) error

    // TestCrossReferences validates inter-contract references resolve
    TestCrossReferences(contractPaths []string) error
}
```

## Conclusion

This API contract specification provides comprehensive interfaces for the Phase 1 Contract Documentation System. The contracts ensure:

- **Systematic audit capabilities** for identifying missing contract documentation
- **Automated generation** of contract documents using standardized templates
- **Comprehensive validation** against project standards and cross-references
- **Template management** for maintaining consistent contract formats
- **Error handling** with actionable feedback and suggestions
- **Progress tracking** for long-running operations
- **Testing support** through mock implementations and test frameworks

The contracts support both programmatic usage through Go interfaces and command-line usage through the existing speckit toolchain, providing flexibility for different development workflows while maintaining consistency with established project patterns.
