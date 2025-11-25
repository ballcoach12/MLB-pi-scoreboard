# Service Interfaces: Web Interface & Emulation

**Date**: November 25, 2025
**Phase**: 1 - Service Interface Design
**Status**: Draft

## Overview

This document defines the service interfaces and dependency injection patterns for the Web Interface and LED Matrix Emulation feature. This feature provides a secure web-based control panel, real-time display emulation, and system configuration management.

## Service Interfaces

### Core & Authentication Services

#### Web Interface Service

The primary orchestration service for the web interface application.

```go
// WebInterfaceService orchestrates the web server and application lifecycle
type WebInterfaceService interface {
    // Lifecycle management
    Start(ctx context.Context) error
    Stop(ctx context.Context) error

    // Server configuration
    GetServerAddress() string
    GetURL() string

    // Browser integration
    LaunchBrowser(ctx context.Context) error

    // Health monitoring
    HealthCheck(ctx context.Context) error
    GetStatus(ctx context.Context) (*WebInterfaceStatus, error)
}
```

#### Authentication Service

Handles user authentication via OAuth and local credentials.

```go
// AuthenticationService manages user authentication and identity verification
type AuthenticationService interface {
    // Local authentication
    AuthenticateLocal(ctx context.Context, username, password string) (*UserIdentity, error)

    // OAuth authentication
    BeginOAuthFlow(ctx context.Context, provider string) (string, error)
    CompleteOAuthFlow(ctx context.Context, provider, code, state string) (*UserIdentity, error)

    // Credential management
    ValidateCredentials(ctx context.Context, username, password string) (bool, error)
    UpdatePassword(ctx context.Context, userID, oldPassword, newPassword string) error

    // Provider management
    GetEnabledProviders(ctx context.Context) ([]string, error)
    IsProviderEnabled(ctx context.Context, provider string) bool
}
```

#### Session Manager

Manages secure user sessions.

```go
// SessionManager handles user session lifecycle and security
type SessionManager interface {
    // Session lifecycle
    CreateSession(ctx context.Context, identity *UserIdentity) (*WebSession, error)
    GetSession(ctx context.Context, sessionID string) (*WebSession, error)
    InvalidateSession(ctx context.Context, sessionID string) error
    TouchSession(ctx context.Context, sessionID string) error

    // Session query
    GetActiveSessions(ctx context.Context) ([]*WebSession, error)
    GetUserSessions(ctx context.Context, userID string) ([]*WebSession, error)

    // Cleanup
    CleanupExpiredSessions(ctx context.Context) error
}
```

#### User Repository

Data access for local users.

```go
// UserRepository provides data access for user entities
type UserRepository interface {
    // CRUD operations
    Create(ctx context.Context, user *User) (*User, error)
    GetByID(ctx context.Context, id string) (*User, error)
    GetByUsername(ctx context.Context, username string) (*User, error)
    Update(ctx context.Context, user *User) (*User, error)
    Delete(ctx context.Context, id string) error

    // Query
    List(ctx context.Context, pagination Pagination) ([]*User, error)
    Count(ctx context.Context) (int64, error)

    // Security
    UpdateLastLogin(ctx context.Context, id string) error
}
```

### Emulation & Display Services

#### Emulation Service

Manages the state and lifecycle of LED matrix emulation sessions.

```go
// EmulationService manages LED matrix emulation sessions
type EmulationService interface {
    // Session management
    StartEmulation(ctx context.Context, config EmulationConfig) (*EmulationSession, error)
    StopEmulation(ctx context.Context, sessionID string) error
    GetSession(ctx context.Context, sessionID string) (*EmulationSession, error)

    // Matrix configuration
    ConfigureMatrix(ctx context.Context, width, height int) error
    GetMatrixConfig(ctx context.Context) (*MatrixConfig, error)

    // State synchronization
    BroadcastFrame(ctx context.Context, frame *DisplayFrame) error
    GetClientCount(ctx context.Context) int
}
```

#### WebSocket Manager

Handles real-time bidirectional communication with browser clients.

```go
// WebSocketManager manages WebSocket connections for real-time updates
type WebSocketManager interface {
    // Connection handling
    HandleConnection(w http.ResponseWriter, r *http.Request) error
    Broadcast(message []byte) error
    SendTo(connectionID string, message []byte) error

    // Connection lifecycle
    Disconnect(connectionID string) error
    DisconnectAll() error

    // Metrics
    GetActiveConnections() int
    GetConnectionInfo(connectionID string) (*ConnectionInfo, error)
}
```

#### WASM Service

Manages the WebAssembly module for client-side rendering.

```go
// WasmService serves and manages the client-side WASM module
type WasmService interface {
    // Asset serving
    GetWasmModule(ctx context.Context) ([]byte, error)
    GetWasmLoader(ctx context.Context) ([]byte, error)

    // Versioning
    GetVersion(ctx context.Context) (string, error)
    CheckCompatibility(ctx context.Context, userAgent string) (bool, error)
}
```

### Configuration & System Services

#### Web Configuration Service

Manages system configuration through the web interface.

```go
// WebConfigService manages system configuration
type WebConfigService interface {
    // Config operations
    GetConfig(ctx context.Context) (*SystemConfig, error)
    UpdateConfig(ctx context.Context, updates ConfigUpdates) error
    ValidateConfig(ctx context.Context, config *SystemConfig) error

    // Factory defaults
    ResetToDefaults(ctx context.Context) error
}
```

#### System Diagnostics Service

Provides system health and diagnostic information.

```go
// SystemDiagnosticsService provides system health and status
type SystemDiagnosticsService interface {
    // Status
    GetSystemStatus(ctx context.Context) (*SystemStatus, error)
    GetResourceUsage(ctx context.Context) (*ResourceUsage, error)

    // Logs
    GetLogs(ctx context.Context, filter LogFilter) ([]LogEntry, error)
}
```

#### Backup Service

Manages configuration backups.

```go
// BackupService manages configuration backups
type BackupService interface {
    // Backup operations
    CreateBackup(ctx context.Context) (*Backup, error)
    RestoreBackup(ctx context.Context, backupID string) error
    ListBackups(ctx context.Context) ([]*Backup, error)
    DeleteBackup(ctx context.Context, backupID string) error
}
```

## Data Models

### Authentication Models

```go
type UserIdentity struct {
    ID          string    `json:"id"`
    Username    string    `json:"username"`
    Role        string    `json:"role"`
    Provider    string    `json:"provider"`
}

type WebSession struct {
    ID          string        `json:"id"`
    UserID      string        `json:"user_id"`
    CreatedAt   time.Time     `json:"created_at"`
    ExpiresAt   time.Time     `json:"expires_at"`
    UserAgent   string        `json:"user_agent"`
    IPAddress   string        `json:"ip_address"`
}

type User struct {
    ID          string    `json:"id"`
    Username    string    `json:"username"`
    PasswordHash string   `json:"-"`
    Role        string    `json:"role"`
    CreatedAt   time.Time `json:"created_at"`
    LastLogin   time.Time `json:"last_login"`
}
```

### Emulation Models

```go
type EmulationConfig struct {
    Width       int       `json:"width"`
    Height      int       `json:"height"`
    RefreshRate int       `json:"refresh_rate"`
}

type EmulationSession struct {
    ID          string    `json:"id"`
    StartTime   time.Time `json:"start_time"`
    Config      EmulationConfig `json:"config"`
    Clients     int       `json:"clients"`
}

type MatrixConfig struct {
    Width       int       `json:"width"`
    Height      int       `json:"height"`
    PixelMapper string    `json:"pixel_mapper"`
}

type DisplayFrame struct {
    Data        []byte    `json:"data"`
    Timestamp   int64     `json:"timestamp"`
    Format      string    `json:"format"`
}
```

### System Models

```go
type SystemConfig struct {
    Display     DisplayConfig `json:"display"`
    Network     NetworkConfig `json:"network"`
    Security    SecurityConfig `json:"security"`
}

type ConfigUpdates map[string]interface{}

type SystemStatus struct {
    Uptime      time.Duration `json:"uptime"`
    Memory      MemoryStats   `json:"memory"`
    CPU         CPUStats      `json:"cpu"`
    Services    map[string]string `json:"services"`
}

type ResourceUsage struct {
    CPUPercent  float64   `json:"cpu_percent"`
    MemoryUsed  uint64    `json:"memory_used"`
    DiskUsed    uint64    `json:"disk_used"`
}

type LogEntry struct {
    Timestamp   time.Time `json:"timestamp"`
    Level       string    `json:"level"`
    Message     string    `json:"message"`
    Source      string    `json:"source"`
}

type Backup struct {
    ID          string    `json:"id"`
    CreatedAt   time.Time `json:"created_at"`
    Size        int64     `json:"size"`
    Version     string    `json:"version"`
}
```

## Error Handling

### Standard Errors

```go
type WebError struct {
    Code        string    `json:"code"`
    Message     string    `json:"message"`
    HTTPStatus  int       `json:"http_status"`
}

const (
    ErrUnauthorized     = "AUTH_REQUIRED"
    ErrForbidden        = "PERMISSION_DENIED"
    ErrNotFound         = "RESOURCE_NOT_FOUND"
    ErrInvalidInput     = "INVALID_INPUT"
    ErrInternalError    = "INTERNAL_ERROR"
)
```
