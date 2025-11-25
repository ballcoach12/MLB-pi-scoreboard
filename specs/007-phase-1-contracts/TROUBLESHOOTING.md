# Troubleshooting: Phase 1 Contract Documentation System

This guide addresses common issues encountered when using the Contract Documentation System.

## Common Issues

### 1. Script Permission Denied

**Symptom**:

```bash
bash: ./.specify/scripts/bash/validate-contracts.sh: Permission denied
```

**Cause**: Scripts are not executable.

**Solution**:

```bash
chmod +x .specify/scripts/bash/*.sh
```

### 2. Validation Fails on "Missing Date Header"

**Symptom**:

```text
❌ Rule Violation: Missing '**Date**:' field in api-contracts.md
```

**Cause**: The contract file is missing the required metadata header.

**Solution**:
Add the following to the top of your markdown file:

```markdown
**Date**: YYYY-MM-DD
**Phase**: 1 - ...
**Status**: Draft
```

Note: The asterisks `**` are required.

### 3. Dependency Graph Generation Fails

**Symptom**:

```text
dot: command not found
```

**Cause**: Graphviz is not installed.

**Solution**:
Install Graphviz:

- Ubuntu/Debian: `sudo apt-get install graphviz`
- macOS: `brew install graphviz`
- Windows: Download installer from graphviz.org

### 4. Go Interface Validation Errors

**Symptom**:

```text
Invalid Go syntax in ...
```

**Cause**: The Go code blocks in your markdown file contain syntax errors.

**Solution**:

1. Extract the code block to a `.go` file.
2. Run `go fmt` or `go build` on it to identify the error.
3. Ensure you have imported necessary packages or defined dummy types if the snippet is incomplete.

### 5. Cross-Reference Validation Failures

**Symptom**:

```text
Broken link in ...
```

**Cause**: A markdown link points to a file that does not exist.

**Solution**:
Check the path in your link `[Link Text](path/to/file.md)`. Ensure it is relative to the current file or absolute from the repo root.

## Debugging

To enable verbose output for scripts, you can often run them with `bash -x`:

```bash
bash -x ./.specify/scripts/bash/validate-contracts.sh
```

## Getting Help

If you encounter an issue not listed here, please check the `specs/007-phase-1-contracts/README.md` or open an issue in the repository.
