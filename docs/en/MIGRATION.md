# Migration Guide

> This document is machine-translated from the Chinese original. [中文](../../MIGRATION.md)

## v2

Applies when migrating from v1.x to v2.x.  
v2.0.0 includes a major refactor. Although Seshat can rebuild data, it is still recommended to follow this guide.

### Before Upgrading

1. Back up `SESHAT_HOME`, at least `tracker` and `user/elo`
2. Close all running Seshat instances
3. Update to 2.0.0 or later

### User Data

User profile, avatar, and collections have moved from `user/info` to `data/user`, and the data structure has changed. v2 does not read the old files.

After upgrading:

1. Open the "User Data" section on the "Manage Data" page
2. Run "Refresh User Data"
3. Verify that the avatar, collections, and "My Ratings" are displayed correctly
4. Manually delete `SESHAT_HOME/user/info`

### Configuration

v2 adds `api_token`, which is only written automatically when the configuration is first generated.  
Configurations upgraded from v1 do not have this field, and the program does not add it automatically.

```toml
[server]
api_token = "random-string"
```

### Custom Backend

When using `backend_url` or `fallback_url` to connect to another Seshat instance, it is recommended to upgrade both sides to v2.  
A v2 frontend connected to a v1 backend may have missing features or data parsing failures.

### API

v2 changes the API. See the [Seshat API Design Notes](../api/design.md) and [OpenAPI Documentation](../api/openapi.yaml) for details.

Regular users who do not integrate Seshat as a service into other applications can skip this section.
