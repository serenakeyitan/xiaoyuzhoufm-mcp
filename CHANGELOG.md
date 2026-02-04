# Changelog

All notable changes to this fork of xiaoyuzhoufm-mcp will be documented in this file.

## [Fork] - 2024-02-04

### Added
- **Proxy Support**: Added comprehensive proxy support to the HTTP client
  - Automatic detection and use of system proxy settings via standard environment variables (`HTTP_PROXY`, `HTTPS_PROXY`, `NO_PROXY`)
  - Custom proxy configuration through `XIAOYUZHOU_PROXY` environment variable
  - Support for both HTTP and SOCKS5 proxies
  - Support for authenticated proxies

### Modified
- Updated `internal/xyzclient/http.go` to include proxy configuration in the HTTP client
- Enhanced README.md with:
  - Fork attribution and modifications section
  - Detailed proxy configuration instructions
  - Multiple proxy setup examples (HTTP, SOCKS5, authenticated)

### Technical Details
- The HTTP client now uses `http.ProxyFromEnvironment` by default
- Added custom proxy override capability via `XIAOYUZHOU_PROXY` environment variable
- Proxy settings are applied at the transport level for all API requests

### Why This Fork?
This fork was created to enable proxy support for users who need to access Xiaoyuzhou FM API through a proxy server, which is useful for:
- Users behind corporate firewalls
- Users in regions with network restrictions
- Development and testing environments with proxy requirements

## Original Version
Based on [MosesHe/xiaoyuzhoufm-mcp](https://github.com/MosesHe/xiaoyuzhoufm-mcp)