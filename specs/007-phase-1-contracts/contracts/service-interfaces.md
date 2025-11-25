# Service Interfaces: Phase 1 Contract Documentation System

**Date**: November 18, 2025
**Phase**: 1 - Service Interface Design
**Status**: Phase 1 Contract Design Complete

## Overview

This document defines the service interfaces and dependency injection patterns for the Phase 1 Contract Documentation System. The interfaces provide clear abstractions for contract auditing, generation, validation, and template management while maintaining testability and modularity.

## Service Interfaces

### File System Abstraction

```go
// FileSystemService abstracts file system operations for testability
type FileSystemService interface {
    // ReadFile reads content from a file path
    ReadFile(ctx context.Context, path string) ([]byte, error)

    // WriteFile writes content to a file path, creating directories as needed
    WriteFile(ctx context.Context, path string, content []byte) error

    // ListDirectory returns all files and directories in a path
    ListDirectory(ctx context.Context, path string) ([]FileInfo, error)

    // FileExists checks if a file exists at the given path
    FileExists(ctx context.Context, path string) (bool, error)

    // CreateDirectory creates a directory and all parent directories
    CreateDirectory(ctx context.Context, path string) error

    // GetFileModTime returns the last modification time of a file
    GetFileModTime(ctx context.Context, path string) (time.Time, error)
}

// FileInfo represents file system information
type FileInfo struct {
    Name    string    `json:"name"`
    Path    string    `json:"path"`
    IsDir   bool      `json:"is_dir"`
    Size    int64     `json:"size"`
    ModTime time.Time `json:"mod_time"`
}
```

### Contract Discovery Service

```go
// ContractDiscoveryService finds and analyzes contract documents
type ContractDiscoveryService interface {
    // DiscoverFeatures finds all feature specification directories
    DiscoverFeatures(ctx context.Context, specsDir string) ([]FeatureInfo, error)

    // AnalyzeFeature analyzes a single feature for contract completeness
    AnalyzeFeature(ctx context.Context, featurePath string) (FeatureAnalysis, error)

    // ScanContractDirectory analyzes contracts in a feature's contracts directory
    ScanContractDirectory(ctx context.Context, contractsDir string) ([]ContractInfo, error)

    // DetectContractType determines the type of a contract document
    DetectContractType(ctx context.Context, contractPath string) (ContractType, error)
}

// FeatureInfo represents basic information about a feature specification
type FeatureInfo struct {
    FeatureNumber string `json:"feature_number"`
    ShortName     string `json:"short_name"`
    FullName      string `json:"full_name"`
    SpecPath      string `json:"spec_path"`
    ContractsPath string `json:"contracts_path"`
    HasContracts  bool   `json:"has_contracts"`
}

// FeatureAnalysis contains detailed analysis results for a feature
type FeatureAnalysis struct {
    Feature           FeatureInfo    `json:"feature"`
    RequiredTypes     []ContractType `json:"required_types"`
    PresentContracts  []ContractInfo `json:"present_contracts"`
    MissingTypes      []ContractType `json:"missing_types"`
    CompletionScore   float64        `json:"completion_score"`
    LastAnalyzed      time.Time      `json:"last_analyzed"`
}

// ContractInfo represents information about a contract document
type ContractInfo struct {
    FilePath     string       `json:"file_path"`
    ContractType ContractType `json:"contract_type"`
    Version      string       `json:"version"`
    Size         int64        `json:"size"`
    LastModified time.Time    `json:"last_modified"`
    IsValid      bool         `json:"is_valid"`
}

// ContractType represents the type of contract document
type ContractType string

const (
    ContractTypeAPI              ContractType = "api-contracts"
    ContractTypeServiceInterface ContractType = "service-interfaces"
    ContractTypeProtocol         ContractType = "protocol-spec"
    ContractTypeWebSocket        ContractType = "websocket-protocol"
    ContractTypeFrameEncoding    ContractType = "frame-encoding"
    ContractTypeRendererAPI      ContractType = "renderer-api"
)
```

### Template Processing Service

```go
// TemplateProcessingService handles template operations and rendering
type TemplateProcessingService interface {
    // LoadTemplate loads a template from the file system
    LoadTemplate(ctx context.Context, templatePath string) (*Template, error)

    // RenderTemplate processes a template with provided variables
    RenderTemplate(ctx context.Context, template *Template, variables map[string]interface{}) (string, error)

    // ValidateTemplate checks template syntax and structure
    ValidateTemplate(ctx context.Context, template *Template) (TemplateValidationResult, error)

    // ExtractVariables identifies template variables that need values
    ExtractVariables(ctx context.Context, template *Template) ([]TemplateVariable, error)
}

// Template represents a contract document template
type Template struct {
    Name        string            `json:"name"`
    Type        ContractType      `json:"type"`
    Version     string            `json:"version"`
    Content     string            `json:"content"`
    Variables   []TemplateVariable `json:"variables"`
    Metadata    TemplateMetadata  `json:"metadata"`
    LoadedAt    time.Time         `json:"loaded_at"`
}

// TemplateVariable defines a variable that can be substituted in templates
type TemplateVariable struct {
    Name         string `json:"name"`
    Description  string `json:"description"`
    Required     bool   `json:"required"`
    DefaultValue string `json:"default_value"`
    Type         string `json:"type"` // string, number, boolean, array
}

// TemplateMetadata contains template metadata
type TemplateMetadata struct {
    Description      string    `json:"description"`
    Author          string    `json:"author"`
    RequiredSections []string  `json:"required_sections"`
    OptionalSections []string  `json:"optional_sections"`
    Examples         []string  `json:"examples"`
    CreatedAt       time.Time `json:"created_at"`
    UpdatedAt       time.Time `json:"updated_at"`
}
```

### Contract Validation Engine

```go
// ContractValidationEngine validates contract documents against rules
type ContractValidationEngine interface {
    // ValidateContract validates a single contract document
    ValidateContract(ctx context.Context, contractPath string, rules []ValidationRule) (ContractValidationResult, error)

    // ValidateStructure checks document structure and sections
    ValidateStructure(ctx context.Context, contractPath string) (StructureValidationResult, error)

    // ValidateContent checks content quality and completeness
    ValidateContent(ctx context.Context, contractPath string) (ContentValidationResult, error)

    // ValidateReferences checks cross-document references
    ValidateReferences(ctx context.Context, contractPaths []string) (ReferenceValidationResult, error)

    // LoadValidationRules loads validation rules for a contract type
    LoadValidationRules(ctx context.Context, contractType ContractType) ([]ValidationRule, error)
}

// ContractValidationResult contains validation results for a contract
type ContractValidationResult struct {
    ContractPath   string            `json:"contract_path"`
    IsValid        bool              `json:"is_valid"`
    Score          float64           `json:"score"`
    Issues         []ValidationIssue `json:"issues"`
    Warnings       []ValidationIssue `json:"warnings"`
    Info           []ValidationIssue `json:"info"`
    ValidatedAt    time.Time         `json:"validated_at"`
    ValidatedBy    string            `json:"validated_by"`
}

// StructureValidationResult contains structure validation results
type StructureValidationResult struct {
    HasRequiredSections bool              `json:"has_required_sections"`
    MissingSections     []string          `json:"missing_sections"`
    ExtraSections       []string          `json:"extra_sections"`
    HeadingStructure    []HeadingInfo     `json:"heading_structure"`
    Issues              []ValidationIssue `json:"issues"`
}

// ContentValidationResult contains content validation results
type ContentValidationResult struct {
    HasExamples      bool              `json:"has_examples"`
    HasErrorHandling bool              `json:"has_error_handling"`
    HasVersioning    bool              `json:"has_versioning"`
    CompletionScore  float64           `json:"completion_score"`
    Issues           []ValidationIssue `json:"issues"`
}

// ReferenceValidationResult contains cross-reference validation results
type ReferenceValidationResult struct {
    TotalReferences   int               `json:"total_references"`
    ValidReferences   int               `json:"valid_references"`
    BrokenReferences  []BrokenReference `json:"broken_references"`
    CircularRefs      []CircularRef     `json:"circular_refs"`
    Issues            []ValidationIssue `json:"issues"`
}
```

### Configuration Management Service

```go
// ConfigurationService manages system configuration
type ConfigurationService interface {
    // LoadConfiguration loads system configuration from file
    LoadConfiguration(ctx context.Context, configPath string) (*SystemConfiguration, error)

    // GetContractTypes returns configured contract types
    GetContractTypes(ctx context.Context) ([]ContractType, error)

    // GetValidationRules returns validation rules for a contract type
    GetValidationRules(ctx context.Context, contractType ContractType) ([]ValidationRule, error)

    // GetTemplateMapping returns template paths for contract types
    GetTemplateMapping(ctx context.Context) (map[ContractType]string, error)

    // UpdateConfiguration updates system configuration
    UpdateConfiguration(ctx context.Context, config *SystemConfiguration) error
}

// SystemConfiguration defines system-wide configuration
type SystemConfiguration struct {
    SpecsDirectory        string                      `json:"specs_directory"`
    TemplatesDirectory    string                      `json:"templates_directory"`
    ScriptsDirectory      string                      `json:"scripts_directory"`
    ContractTypes         []ContractType              `json:"contract_types"`
    ValidationRules       map[ContractType][]ValidationRule `json:"validation_rules"`
    TemplateMapping       map[ContractType]string     `json:"template_mapping"`
    OutputFormats         []string                    `json:"output_formats"`
    LogLevel              string                      `json:"log_level"`
    Features              FeatureConfiguration        `json:"features"`
}

// FeatureConfiguration defines feature-specific settings
type FeatureConfiguration struct {
    RequiredContracts map[string][]ContractType `json:"required_contracts"`
    CustomValidation  map[string][]ValidationRule `json:"custom_validation"`
    TemplateOverrides map[string]map[ContractType]string `json:"template_overrides"`
}
```

### Reporting Service

```go
// ReportingService generates reports and summaries
type ReportingService interface {
    // GenerateAuditReport creates a comprehensive audit report
    GenerateAuditReport(ctx context.Context, auditResults []AuditResult) (*AuditReport, error)

    // GenerateValidationReport creates a validation summary report
    GenerateValidationReport(ctx context.Context, validationResults []ContractValidationResult) (*ValidationReport, error)

    // GenerateCompletionReport creates a completion status report
    GenerateCompletionReport(ctx context.Context, features []FeatureAnalysis) (*CompletionReport, error)

    // ExportReport exports a report in the specified format
    ExportReport(ctx context.Context, report interface{}, format ReportFormat) ([]byte, error)
}

// AuditReport contains comprehensive audit results
type AuditReport struct {
    GeneratedAt      time.Time         `json:"generated_at"`
    TotalFeatures    int               `json:"total_features"`
    CompleteFeatures int               `json:"complete_features"`
    PartialFeatures  int               `json:"partial_features"`
    EmptyFeatures    int               `json:"empty_features"`
    OverallScore     float64           `json:"overall_score"`
    FeatureResults   []FeatureAnalysis `json:"feature_results"`
    Summary          AuditSummary      `json:"summary"`
    Recommendations  []string          `json:"recommendations"`
}

// CompletionReport contains completion status across all features
type CompletionReport struct {
    GeneratedAt       time.Time                    `json:"generated_at"`
    CompletionByType  map[ContractType]float64     `json:"completion_by_type"`
    MissingContracts  map[string][]ContractType    `json:"missing_contracts"`
    PriorityActions   []PriorityAction             `json:"priority_actions"`
    EstimatedEffort   map[string]int               `json:"estimated_effort"` // hours
}

// ReportFormat defines available report export formats
type ReportFormat string

const (
    ReportFormatJSON     ReportFormat = "json"
    ReportFormatMarkdown ReportFormat = "markdown"
    ReportFormatHTML     ReportFormat = "html"
    ReportFormatCSV      ReportFormat = "csv"
)
```

## Dependency Injection Container

```go
// ServiceContainer manages service dependencies and lifecycle
type ServiceContainer interface {
    // RegisterService registers a service implementation
    RegisterService(serviceName string, service interface{}) error

    // GetService retrieves a registered service
    GetService(serviceName string) (interface{}, error)

    // InitializeServices initializes all registered services
    InitializeServices(ctx context.Context) error

    // ShutdownServices gracefully shuts down all services
    ShutdownServices(ctx context.Context) error

    // HealthCheck checks health of all services
    HealthCheck(ctx context.Context) (map[string]error, error)
}

// ServiceProvider defines service provider interface
type ServiceProvider interface {
    // Provide creates and configures service instances
    Provide(container ServiceContainer) error

    // Name returns the provider name
    Name() string

    // Dependencies returns required service dependencies
    Dependencies() []string
}
```

## Service Implementation Patterns

### Context and Cancellation

All service methods accept a `context.Context` parameter to support:

- Request timeouts and cancellation
- Distributed tracing and logging correlation
- Request-scoped values and metadata
- Graceful shutdown coordination

### Error Handling

Services use structured error types that include:

- Error codes for programmatic handling
- Human-readable messages for user display
- Context information for debugging
- Retry guidance for transient failures
- Suggestions for resolution

### Logging and Metrics

Service implementations should include:

- Structured logging with correlation IDs
- Performance metrics for operation timing
- Counter metrics for success/failure rates
- Health check endpoints for monitoring

### Testing Support

All interfaces include:

- Mock implementations for unit testing
- Test fixtures for integration testing
- Contract tests to verify interface compliance
- Performance benchmarks for critical paths

## Conclusion

These service interfaces provide a comprehensive foundation for the Phase 1 Contract Documentation System. The interfaces ensure:

- **Clear separation of concerns** between different system responsibilities
- **Testability** through dependency injection and interface-based design
- **Modularity** allowing independent development and testing of components
- **Extensibility** supporting future enhancements without breaking changes
- **Observability** through structured logging and metrics integration
- **Reliability** through proper error handling and graceful degradation

The interfaces follow established Go patterns and integrate seamlessly with the existing MLB scoreboard project architecture.
