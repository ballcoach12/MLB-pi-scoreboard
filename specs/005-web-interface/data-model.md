# Data Model: 005 Web Configuration & LED Matrix Emulation

## Entities Overview

1. UserCredentials
2. OAuthSession
3. WebSession
4. EmulationSession
5. DisplayFrame
6. ConfigurationSet
7. ModeState
8. AuditLogEntry
9. BackupSnapshot
10. BrowserClient

---
## 1. UserCredentials
Fields:
- id: string (UUID)
- username: string (min 3, max 64)
- passwordHash: string (bcrypt)
- role: enum {admin, viewer}
- createdAt: time
- lastLoginAt: time (nullable)
- failedAttempts: int (>=0)
Validation:
- username unique
- passwordHash must be bcrypt prefix `$2b$`
State Transitions:
- failedAttempts increments on invalid password; reset on success; lockout after 5 → requires manual reset

## 2. OAuthSession
Fields:
- stateToken: string (random, single-use)
- provider: enum {google}
- createdAt: time
- expiresAt: time (15 min)
- consumed: bool
Validation:
- stateToken unique
State Transitions:
- New → Pending → Consumed (on callback) → Expired (time)

## 3. WebSession
Fields:
- id: string (secure random)
- userId: string (UserCredentials.id or oauth virtual id)
- authMethod: enum {oauth, local}
- createdAt: time
- lastActivityAt: time
- roles: []string (derived)
- ipAddress: string
- userAgent: string
- csrfToken: string
Validation:
- lastActivityAt updated each request
- expires after inactivity threshold (e.g., 2h) or absolute (8h) → terminated

## 4. EmulationSession
Fields:
- id: string
- matrixWidth: int (32|64)
- matrixHeight: int (32|64)
- startedAt: time
- active: bool
- connectedClients: int
- frameCount: int
- lastFrameAt: time
Validation:
- width/height combinations: (32,32), (64,32), (64,64)
State:
- Created → Active → Terminated

## 5. DisplayFrame
Fields:
- sequence: uint64
- generatedAt: time
- matrixWidth: int
- matrixHeight: int
- pixels: [][][3]uint8 (row-major RGB)
- mode: string (live|offseason|stats|demo|pregame)
- source: enum {physical, emulation}
Validation:
- pixels len == matrixHeight; each row len == matrixWidth

## 6. ConfigurationSet
Fields:
- id: string (always "active")
- version: int
- updatedAt: time
- teamPreferences: []string (MLB team codes)
- displayMode: string
- timing: struct { refreshIntervalMs: int }
- apiKeys: map[string]string (redacted on read for viewer)
- logoMode: enum {ascii, abbreviation, disabled}
Validation:
- teamPreferences non-empty
- refreshIntervalMs >= 500
State:
- Update increments version and updatedAt

## 7. ModeState
Fields:
- currentMode: string
- lastChangedAt: time
- parameters: map[string]any
Validation:
- currentMode in allowed list
State:
- Mode switch updates lastChangedAt

## 8. AuditLogEntry
Fields:
- id: string
- timestamp: time
- actorUserId: string (nullable if unauth attempt)
- action: string (LOGIN_SUCCESS, LOGIN_FAILURE, CONFIG_UPDATE, MODE_SWITCH, BACKUP_CREATE, BACKUP_RESTORE)
- details: map[string]string
- ipAddress: string
Validation:
- action in known set

## 9. BackupSnapshot
Fields:
- id: string (timestamp-based)
- createdAt: time
- version: int
- payload: ConfigurationSet (embedded)
- checksum: string (SHA256 of serialized payload)
Validation:
- checksum must match during restore
State:
- Created → Stored → Restored (reference only)

## 10. BrowserClient
Fields:
- id: string
- sessionId: string (WebSession.id or anon)
- connectedAt: time
- lastPingAt: time
- status: enum {connected, reconnecting, disconnected}
- userAgent: string
Validation:
- status transitions: connected → reconnecting → connected OR disconnected

---
## Relationships
- WebSession.userId → UserCredentials.id
- EmulationSession has many BrowserClients
- EmulationSession publishes many DisplayFrames
- ConfigurationSet referenced by ModeState & backup snapshots
- AuditLogEntry.actorUserId → UserCredentials.id

## Derived Data / Indices
- sessions by userId
- audit logs by action/time range
- frames by sequence (monotonic)
- browser clients by status

## Validation Rules Summary
- Enforce mode enumeration
- Enforce matrix dimension combinations
- Enforce password lockout after threshold
- Redact sensitive configuration fields for viewer role

## Notes
- Persist minimal state to existing config system (ConfigurationSet + BackupSnapshot)
- Sessions & frames ephemeral (in-memory)
- All time fields UTC
