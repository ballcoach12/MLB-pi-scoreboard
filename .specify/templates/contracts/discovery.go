package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// ContractInfo represents discovered contract document metadata
type ContractInfo struct {
	FeatureName     string                 `json:"feature_name"`
	ContractType    string                 `json:"contract_type"`
	FilePath        string                 `json:"file_path"`
	Version         string                 `json:"version,omitempty"`
	Date            string                 `json:"date,omitempty"`
	Phase           string                 `json:"phase,omitempty"`
	Status          string                 `json:"status,omitempty"`
	Sections        map[string]interface{} `json:"sections"`
	CrossReferences []CrossReference       `json:"cross_references"`
	GoInterfaces    []GoInterface          `json:"go_interfaces"`
	Metrics         ContractMetrics        `json:"metrics"`
}

// CrossReference represents a reference to another contract or section
type CrossReference struct {
	SourceSection  string `json:"source_section"`
	TargetContract string `json:"target_contract"`
	TargetSection  string `json:"target_section,omitempty"`
	ReferenceType  string `json:"reference_type"`
	IsResolved     bool   `json:"is_resolved"`
}

// GoInterface represents a Go interface found in the contract
type GoInterface struct {
	InterfaceName       string `json:"interface_name"`
	MethodCount         int    `json:"method_count"`
	HasContextParameter bool   `json:"has_context_parameter"`
	HasErrorReturn      bool   `json:"has_error_return"`
	HasHealthCheck      bool   `json:"has_health_check"`
	HasDocumentation    bool   `json:"has_documentation"`
}

// ContractMetrics contains quantitative metrics about the contract
type ContractMetrics struct {
	TotalSections           int     `json:"total_sections"`
	RequiredSectionsPresent int     `json:"required_sections_present"`
	CompletenessScore       float64 `json:"completeness_score"`
	ContentLength           int     `json:"content_length"`
	InterfaceCount          int     `json:"interface_count"`
	ErrorTypeCount          int     `json:"error_type_count"`
	CrossReferenceCount     int     `json:"cross_reference_count"`
	ValidationIssues        int     `json:"validation_issues"`
}

// DiscoveryConfig configures the contract discovery process
type DiscoveryConfig struct {
	RootPath         string   `json:"root_path"`
	ContractDirs     []string `json:"contract_dirs"`
	FilePatterns     []string `json:"file_patterns"`
	ExcludePatterns  []string `json:"exclude_patterns"`
	RequiredSections []string `json:"required_sections"`
	ValidationRules  []string `json:"validation_rules"`
}

// ContractDiscovery handles finding and analyzing contract documents
type ContractDiscovery struct {
	config            DiscoveryConfig
	contractTypeRegex *regexp.Regexp
	interfaceRegex    *regexp.Regexp
	crossRefRegex     *regexp.Regexp
	versionRegex      *regexp.Regexp
	dateRegex         *regexp.Regexp
}

// NewContractDiscovery creates a new contract discovery instance
func NewContractDiscovery(config DiscoveryConfig) *ContractDiscovery {
	return &ContractDiscovery{
		config:            config,
		contractTypeRegex: regexp.MustCompile(`(?i)contract[s]?[/\-]?(api-contracts|service-interfaces|protocol-spec|websocket-protocol|frame-encoding|renderer-api)\.md`),
		interfaceRegex:    regexp.MustCompile(`type\s+([A-Z][a-zA-Z0-9]*)\s+interface\s*\{`),
		crossRefRegex:     regexp.MustCompile(`\[(.*?)\]\((.*?\.md.*?)\)`),
		versionRegex:      regexp.MustCompile(`[Vv]ersion:?\s*(\d+\.\d+\.\d+)`),
		dateRegex:         regexp.MustCompile(`[Dd]ate:?\s*(\d{4}-\d{2}-\d{2})`),
	}
}

// DiscoverContracts finds all contract documents in the specified directories
func (cd *ContractDiscovery) DiscoverContracts() ([]ContractInfo, error) {
	var contracts []ContractInfo

	for _, contractDir := range cd.config.ContractDirs {
		fullPath := filepath.Join(cd.config.RootPath, contractDir)

		err := filepath.WalkDir(fullPath, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				// Skip directories that don't exist or aren't accessible
				if os.IsNotExist(err) || os.IsPermission(err) {
					return nil
				}
				return err
			}

			if d.IsDir() {
				return nil
			}

			// Check if file matches any of the patterns
			if !cd.matchesPatterns(path) {
				return nil
			}

			// Check if file should be excluded
			if cd.shouldExclude(path) {
				return nil
			}

			contractInfo, err := cd.AnalyzeContract(path)
			if err != nil {
				fmt.Printf("Warning: Failed to analyze contract %s: %v\n", path, err)
				return nil
			}

			contracts = append(contracts, contractInfo)
			return nil
		})

		if err != nil && !os.IsNotExist(err) {
			return nil, fmt.Errorf("error walking directory %s: %w", fullPath, err)
		}
	}

	return contracts, nil
}

// AnalyzeContract performs detailed analysis of a contract document
func (cd *ContractDiscovery) AnalyzeContract(filePath string) (ContractInfo, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return ContractInfo{}, fmt.Errorf("failed to read file: %w", err)
	}

	contentStr := string(content)

	contract := ContractInfo{
		FilePath:        filePath,
		Sections:        make(map[string]interface{}),
		CrossReferences: []CrossReference{},
		GoInterfaces:    []GoInterface{},
	}

	// Extract basic metadata
	contract.FeatureName = cd.extractFeatureName(filePath)
	contract.ContractType = cd.extractContractType(filePath)
	contract.Version = cd.extractVersion(contentStr)
	contract.Date = cd.extractDate(contentStr)
	contract.Phase = cd.extractPhase(contentStr)
	contract.Status = cd.extractStatus(contentStr)

	// Analyze document structure
	contract.Sections = cd.analyzeSections(contentStr)
	contract.CrossReferences = cd.extractCrossReferences(contentStr, filePath)
	contract.GoInterfaces = cd.extractGoInterfaces(contentStr)

	// Calculate metrics
	contract.Metrics = cd.calculateMetrics(contract, contentStr)

	return contract, nil
}

// extractFeatureName extracts the feature name from file path
func (cd *ContractDiscovery) extractFeatureName(filePath string) string {
	// Look for pattern like "specs/001-feature-name/" or "contracts/feature-name/"
	parts := strings.Split(filepath.Dir(filePath), "/")

	for i, part := range parts {
		// Look for numbered directory pattern like "001-feature-name"
		if matched, _ := regexp.MatchString(`^\d{3}-`, part); matched {
			return strings.TrimPrefix(part, regexp.MustCompile(`^\d{3}-`).FindString(part))
		}

		// Look for "contracts" directory followed by feature name
		if part == "contracts" && i+1 < len(parts) {
			return parts[i+1]
		}

		// Look for "specs" directory followed by feature name
		if part == "specs" && i+1 < len(parts) {
			featurePart := parts[i+1]
			return strings.TrimPrefix(featurePart, regexp.MustCompile(`^\d{3}-`).FindString(featurePart))
		}
	}

	// Fallback: use directory name
	return filepath.Base(filepath.Dir(filePath))
}

// extractContractType determines contract type from filename
func (cd *ContractDiscovery) extractContractType(filePath string) string {
	filename := filepath.Base(filePath)

	typeMap := map[string]string{
		"api-contracts.md":      "api-contracts",
		"service-interfaces.md": "service-interfaces",
		"protocol-spec.md":      "protocol-spec",
		"websocket-protocol.md": "websocket-protocol",
		"frame-encoding.md":     "frame-encoding",
		"renderer-api.md":       "renderer-api",
	}

	if contractType, exists := typeMap[filename]; exists {
		return contractType
	}

	// Check for pattern matching
	matches := cd.contractTypeRegex.FindStringSubmatch(filePath)
	if len(matches) > 1 {
		return matches[1]
	}

	return "unknown"
}

// extractVersion extracts version information from content
func (cd *ContractDiscovery) extractVersion(content string) string {
	matches := cd.versionRegex.FindStringSubmatch(content)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}

// extractDate extracts date information from content
func (cd *ContractDiscovery) extractDate(content string) string {
	matches := cd.dateRegex.FindStringSubmatch(content)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}

// extractPhase extracts development phase from content
func (cd *ContractDiscovery) extractPhase(content string) string {
	phaseRegex := regexp.MustCompile(`(?i)phase[:\s]*(.+?)(?:\n|$)`)
	matches := phaseRegex.FindStringSubmatch(content)
	if len(matches) > 1 {
		return strings.TrimSpace(matches[1])
	}
	return ""
}

// extractStatus extracts status information from content
func (cd *ContractDiscovery) extractStatus(content string) string {
	statusRegex := regexp.MustCompile(`(?i)status[:\s]*(draft|review|approved|deprecated)`)
	matches := statusRegex.FindStringSubmatch(content)
	if len(matches) > 1 {
		return matches[1]
	}
	return "draft" // Default status
}

// analyzeSections analyzes document section structure
func (cd *ContractDiscovery) analyzeSections(content string) map[string]interface{} {
	sections := make(map[string]interface{})

	// Define section patterns to look for
	sectionPatterns := map[string]*regexp.Regexp{
		"overview":                    regexp.MustCompile(`(?i)##?\s+(overview|introduction)`),
		"external_api_contracts":      regexp.MustCompile(`(?i)##?\s+.*api.*contract`),
		"internal_service_interfaces": regexp.MustCompile(`(?i)##?\s+.*service.*interface`),
		"message_contracts":           regexp.MustCompile(`(?i)##?\s+.*message.*contract`),
		"error_contract_standards":    regexp.MustCompile(`(?i)##?\s+.*error.*contract`),
		"contract_versioning":         regexp.MustCompile(`(?i)##?\s+.*version`),
		"testing_contracts":           regexp.MustCompile(`(?i)##?\s+.*test.*contract`),
	}

	for sectionName, pattern := range sectionPatterns {
		present := pattern.MatchString(content)
		sections[sectionName] = map[string]interface{}{
			"present": present,
		}

		if present && sectionName == "overview" {
			// Check content length for overview
			overviewMatch := pattern.FindStringIndex(content)
			if overviewMatch != nil {
				// Find next section or end of document
				nextSection := regexp.MustCompile(`\n##?\s+`).FindStringIndex(content[overviewMatch[1]:])
				endIndex := len(content)
				if nextSection != nil {
					endIndex = overviewMatch[1] + nextSection[0]
				}

				overviewContent := content[overviewMatch[1]:endIndex]
				sections[sectionName].(map[string]interface{})["content_length"] = len(strings.TrimSpace(overviewContent))
				sections[sectionName].(map[string]interface{})["has_feature_description"] = strings.Contains(strings.ToLower(overviewContent), "feature")
			}
		}
	}

	return sections
}

// extractCrossReferences finds cross-references to other documents
func (cd *ContractDiscovery) extractCrossReferences(content, sourcePath string) []CrossReference {
	var refs []CrossReference

	matches := cd.crossRefRegex.FindAllStringSubmatch(content, -1)

	for _, match := range matches {
		if len(match) >= 3 {
			targetPath := match[2]

			// Determine if this is a contract reference
			if strings.Contains(targetPath, ".md") {
				ref := CrossReference{
					SourceSection:  "document", // Could be enhanced to find actual section
					TargetContract: targetPath,
					ReferenceType:  cd.determineReferenceType(match[1]),
					IsResolved:     cd.isReferenceResolved(targetPath, sourcePath),
				}
				refs = append(refs, ref)
			}
		}
	}

	return refs
}

// extractGoInterfaces finds Go interface definitions in the document
func (cd *ContractDiscovery) extractGoInterfaces(content string) []GoInterface {
	var interfaces []GoInterface

	matches := cd.interfaceRegex.FindAllStringSubmatch(content, -1)

	for _, match := range matches {
		if len(match) >= 2 {
			interfaceName := match[1]

			// Find the interface body
			interfaceStart := strings.Index(content, match[0])
			if interfaceStart == -1 {
				continue
			}

			// Find matching closing brace
			braceCount := 1
			bodyStart := interfaceStart + len(match[0])
			bodyEnd := bodyStart

			for i := bodyStart; i < len(content) && braceCount > 0; i++ {
				if content[i] == '{' {
					braceCount++
				} else if content[i] == '}' {
					braceCount--
				}
				bodyEnd = i
			}

			interfaceBody := content[bodyStart:bodyEnd]

			// Analyze interface methods
			methodRegex := regexp.MustCompile(`\n\s*([A-Z][a-zA-Z0-9]*)\s*\([^)]*\)\s*(?:\([^)]*\))?\s*(?:error)?`)
			methods := methodRegex.FindAllString(interfaceBody, -1)

			goInterface := GoInterface{
				InterfaceName:       interfaceName,
				MethodCount:         len(methods),
				HasContextParameter: strings.Contains(interfaceBody, "context.Context"),
				HasErrorReturn:      strings.Contains(interfaceBody, ") error") || strings.Contains(interfaceBody, "error)"),
				HasHealthCheck:      strings.Contains(interfaceBody, "HealthCheck"),
				HasDocumentation:    cd.hasDocumentation(content, interfaceStart),
			}

			interfaces = append(interfaces, goInterface)
		}
	}

	return interfaces
}

// calculateMetrics computes quantitative metrics for the contract
func (cd *ContractDiscovery) calculateMetrics(contract ContractInfo, content string) ContractMetrics {
	totalSections := len(contract.Sections)
	requiredSections := cd.countRequiredSections(contract.Sections)

	completenessScore := 0.0
	if totalSections > 0 {
		completenessScore = float64(requiredSections) / float64(len(cd.config.RequiredSections))
		if completenessScore > 1.0 {
			completenessScore = 1.0
		}
	}

	// Count error types
	errorTypeRegex := regexp.MustCompile(`type\s+\w*[Ee]rror\s+struct`)
	errorTypes := errorTypeRegex.FindAllString(content, -1)

	return ContractMetrics{
		TotalSections:           totalSections,
		RequiredSectionsPresent: requiredSections,
		CompletenessScore:       completenessScore,
		ContentLength:           len(content),
		InterfaceCount:          len(contract.GoInterfaces),
		ErrorTypeCount:          len(errorTypes),
		CrossReferenceCount:     len(contract.CrossReferences),
		ValidationIssues:        0, // Would be populated by validation
	}
}

// Helper methods

func (cd *ContractDiscovery) matchesPatterns(path string) bool {
	for _, pattern := range cd.config.FilePatterns {
		if matched, _ := filepath.Match(pattern, filepath.Base(path)); matched {
			return true
		}

		// Also try full path matching
		if matched, _ := filepath.Match(pattern, path); matched {
			return true
		}
	}
	return false
}

func (cd *ContractDiscovery) shouldExclude(path string) bool {
	for _, pattern := range cd.config.ExcludePatterns {
		if matched, _ := filepath.Match(pattern, filepath.Base(path)); matched {
			return true
		}

		if matched, _ := filepath.Match(pattern, path); matched {
			return true
		}
	}
	return false
}

func (cd *ContractDiscovery) determineReferenceType(linkText string) string {
	linkLower := strings.ToLower(linkText)

	if strings.Contains(linkLower, "interface") {
		return "interface"
	} else if strings.Contains(linkLower, "error") {
		return "error"
	} else if strings.Contains(linkLower, "config") {
		return "configuration"
	} else if strings.Contains(linkLower, "type") {
		return "type"
	}

	return "interface" // Default
}

func (cd *ContractDiscovery) isReferenceResolved(targetPath, sourcePath string) bool {
	// Convert relative path to absolute
	baseDir := filepath.Dir(sourcePath)
	fullTargetPath := filepath.Join(baseDir, targetPath)

	// Clean the path
	fullTargetPath = filepath.Clean(fullTargetPath)

	// Check if file exists
	_, err := os.Stat(fullTargetPath)
	return err == nil
}

func (cd *ContractDiscovery) hasDocumentation(content string, interfaceStart int) bool {
	// Look backwards from interface start for documentation comments
	lines := strings.Split(content[:interfaceStart], "\n")

	for i := len(lines) - 1; i >= 0 && i >= len(lines)-5; i-- {
		line := strings.TrimSpace(lines[i])
		if strings.HasPrefix(line, "//") {
			return true
		}
		if line != "" && !strings.HasPrefix(line, "//") {
			break
		}
	}

	return false
}

func (cd *ContractDiscovery) countRequiredSections(sections map[string]interface{}) int {
	count := 0
	for _, requiredSection := range cd.config.RequiredSections {
		if sectionData, exists := sections[requiredSection]; exists {
			if sectionMap, ok := sectionData.(map[string]interface{}); ok {
				if present, ok := sectionMap["present"].(bool); ok && present {
					count++
				}
			}
		}
	}
	return count
}

// Main function for command-line usage
func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <config-file>\n", os.Args[0])
		os.Exit(1)
	}

	configFile := os.Args[1]
	configData, err := os.ReadFile(configFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading config file: %v\n", err)
		os.Exit(1)
	}

	var config DiscoveryConfig
	if err := json.Unmarshal(configData, &config); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing config: %v\n", err)
		os.Exit(1)
	}

	discovery := NewContractDiscovery(config)
	contracts, err := discovery.DiscoverContracts()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error discovering contracts: %v\n", err)
		os.Exit(1)
	}

	// Output results as JSON
	output, err := json.MarshalIndent(contracts, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error marshaling output: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(string(output))
}
