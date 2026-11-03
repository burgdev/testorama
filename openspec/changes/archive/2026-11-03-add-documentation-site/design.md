## Context

Spec 13 (Diátaxis separation enforced in review checklist; /docs unauthenticated static;
reference generated to avoid drift; glossary incl. lifecycle/verdict/status/state).

## Goals / Non-Goals

**Goals:** complete guides for M0-era features; generated API reference for v1 endpoints;
docs build warning-free in CI; /docs served by the binary. **Non-Goals:** i18n, community
section, interactive playground, blog.

## Decisions

- tools/docgen (Go) renders OpenAPI → markdown pages; drift-checked against fixtures (10).
- Docs version in nav from release; single site (no Zensical projects split yet).
- Depends on the OpenAPI emitter from add-api-versioning (docgen consumes artifacts).
- Sized for two sittings (content pass, then generation/serving pass) — two commits are fine.
