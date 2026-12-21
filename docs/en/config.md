# Configuration

> This document is machine-translated from the Chinese original. [中文](../config.md)

If you do not understand the actual purpose of each setting, keep the defaults and do not modify them.  
All files that need manual editing are in `toml` format. Please do not, and do not need to, manually edit `json` data files.

When running, the program reads the `SESHAT_HOME` environment variable as its main directory.  
All data related to program operation is stored there.  
When `SESHAT_HOME` is not set, `~/.vSoft/Seshat` is used as the main directory.

The configuration file is `config.toml` in the main directory. If it does not exist, the program generates it automatically.  
The automatically generated file is already filled with default values.

The `base_url`, `next_base_url`, `backend_url`, `fallback_url`, `next_backend_url`, and `next_fallback_url` below can all point to another Seshat instance or compatible endpoint.  
Seshat v2 and later optimizes this usage.

## bind_addr (Listen Address)

For local access only, the default `127.0.0.1` is sufficient. Setting it to `0.0.0.0` exposes the service to the LAN or public internet.  
Avoid mapping it directly to the public internet; if necessary, use a reverse proxy or VPN for access control.

## api_token (Local API Token)

Protects POST requests to the local API from being called by other web pages.  
A random token is generated automatically when the configuration is first created and can be changed manually later.  
Leave it empty to disable POST request verification.

## data_home (Data Directory)

The data directory is stored in `/data` under the main directory by default. It contains JSON and image data fetched from upstream, as well as local indexes.  
The size of the data directory depends on the number of entries you fetch. Each entry is about 20 MB including images and other data, for reference only.

## concurrency (Concurrent Tasks)

This includes two settings, `concurrency_info` and `concurrency_image`.  
Each background task opens 4 to 12 HTTP connections, so do not set these too high to avoid rate limiting.

## base_url (Upstream URL)

Controls where the backend sends requests when fetching data. The default is the Bangumi API endpoint.  
Leave it empty to disable data fetching; upstream ID search will also be hidden. It is recommended not to change it.

## next_base_url (Next Upstream URL)

Controls the Next API address the backend uses when fetching character and person albums. The default is `https://next.bgm.tv`.  
Leave it empty to disable album fetching. When pointing to another Seshat instance, the address must include `/api`.

## access (Access Token)

To fetch restricted entries that are unavailable anonymously, configure a personal access token.  
Create a token on the [Bangumi Personal Access Token](https://next.bgm.tv/demo/access-token) page and fill it in:

```toml
[access]
bangumi_access_token = "access-token"
```

Restart Seshat after changing it.  
The token is used by the backend when fetching data, and is also automatically carried by frontend requests to the remote API in fallback or custom backend mode.  
If you do not fetch restricted entries frequently, setting the shortest validity period of 7 days is recommended to prevent token leaks.

## proxy (Proxy)

Controls the HTTP proxy used by the backend when fetching data, for networks with restricted upstream access.  
Fill in both `host` (IP or domain) and `port`, for example:

```toml
[proxy]
host = "127.0.0.1"
port = 7890
```

An empty `host` disables the proxy. This proxy only applies to backend fetching (data and images), not to requests initiated by the frontend.

If your proxy tool supports TUN mode, you do not need to configure this separately.

## backend_url (Backend URL)

Controls the backend address the frontend uses when requesting data. When empty, the local backend is used.  
The frontend displays features based on the backend's capabilities. See "Frontend Request Behavior" below for details.

### Connecting to a Backend Compatible with the Seshat API

When connecting to another Seshat instance, the address must include `/api`:  
`backend_url = "http://192.168.1.10:12500/api"`

### Connecting to the Bangumi Backend

You can set this to `https://api.bgm.tv`, and the frontend will directly access Bangumi for live data.

Direct connection to Bangumi is not recommended; Seshat is intended for offline browsing of an anime database.

### Frontend Request Behavior

- Always local: pages, static resources, settings, opening links
- Always remote: details, images, episodes, users, collections, search
- Prefer remote, fall back to local: lists, name indexes
- Based on capabilities, remote: ELO, stats, tags, fetch, Tracker, tasks, events, upstream search, bundles, albums, orphan cleanup

When the remote lacks a capability, the corresponding frontend entry is hidden.  
Since Seshat currently has no authentication, avoid exposing your service to the public internet or untrusted LANs.

## fallback_url (Fallback URL)

When a request to the backend returns 404, it falls back to this address. Default is empty, with fallback disabled.

If you set this to `https://api.bgm.tv`, Seshat can automatically fall back to the online endpoint when some data is not stored locally.  
This allows more data to be viewed when a network connection is available.

To enable fallback, it is recommended to fetch all data completely once without fallback enabled first, then enable it to ensure local data is correct.

## next_backend_url (Next Backend URL)

Controls the Next API address the frontend uses when requesting character and person albums. When empty, it follows `backend_url`; in local mode, it uses the local `/api/p1` endpoints.  
When connecting to another Seshat instance, the address must include `/api`, like `backend_url`.  
To use the Next API directly, set it to `https://next.bgm.tv`.

## next_fallback_url (Next Fallback URL)

When a Next API request does not return a successful response, it falls back to this address. When empty, it follows `fallback_url`; when `fallback_url` is also empty, fallback is disabled.  
If you set this to the Next API address, Seshat can fall back to the online endpoint when album data is not stored locally.
