---
status: accepted
date: 2026-12-17
---
# Agents use MCP with personal tokens and few tools

Users want an agent such as Claude to look at their trips, receipts and claims and to file a receipt from a chat. Spesen serves the Model Context Protocol at `/mcp` from the same binary, with the official Go SDK. A generic REST client on the OpenAPI document was not chosen: hosted agents connect to MCP servers, not to arbitrary APIs, and one tool per Huma operation would fill the agent's context with about fifty tools.

The server is stateless and answers with JSON, not server-sent events. Revision 2026-07-28 removed sessions and replaced server-to-client requests during a call; the remaining use of a stream, progress messages, does not fit calls that take milliseconds. JSON also passes reverse proxies that buffer or cut long responses. Clients of 2025-03-26 and later, which use streamable HTTP, are served the same way; clients of 2024-11-05 need a stream opened beforehand and cannot connect.

The tools are few and task-shaped, return compact JSON once (no duplicate structured content) and call `internal/app`, so ownership checks, upload checks and the audit trail are the ones of the web API. The agent reads and uploads into the inbox. Confirming receipts, changing expenses and submitting claims stay in the web app, because they change what is paid out and the user checks every value (ADR 0008).

A user authenticates an agent with a personal API token shown once and stored as a hash. Tokens are valid only at `/mcp`. OAuth, which hosted clients such as claude.ai expect, and serving skills over MCP (SEP-2640) are extensions; the token model does not prevent adding them.
