# API Contracts: Web Interface

**Date**: November 25, 2025
**Phase**: 1 - API Contract Design
**Status**: Draft

## Overview

This document defines the external API contracts for the Web Interface. The API is defined using OpenAPI 3.0.

## API Endpoints

The full API specification is available in [openapi.yaml](./openapi.yaml).

### Summary of Endpoints

- `POST /api/auth/login`: Authenticate user
- `GET /api/system/status`: Get system status
- `GET /api/emulation/ws`: WebSocket connection for emulation

## Data Models

See `openapi.yaml` for detailed schema definitions.

## Error Handling

See `openapi.yaml` for error response schemas.
