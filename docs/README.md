# Documentation Index

This directory contains all technical documentation for the Galactic Crew Management System testing and quality assurance work.

## Start Here

If you're new to this project, read the documentation in this order:

### 1. Foundation
- **[ADR-0001: Test Strategy & Systems Thinking](adr/0001-test-strategy-and-systems-thinking.md)** (261 lines)
  - Architectural decision record covering test strategy, risk journeys, test types, and evolution approach
  - **Start here** to understand the overall testing philosophy

### 2. Implementation Guides
- **[Flake Resistance Strategy](FLAKE_RESISTANCE.md)** (184 lines)
  - How we prevent and fix flaky tests
  - Patterns for deterministic testing
  - Test isolation techniques

- **[Observability & Debugging Guide](OBSERVABILITY.md)** (245 lines)
  - How to debug test failures using request IDs
  - Log correlation techniques
  - Trace analysis with Playwright

### 3. AI Usage & Safety
- **[AI Usage Notes](AI_NOTES.md)** (328 lines)
  - Complete record of AI assistance for all 8 assessment steps
  - Prompts, verification methods, and manual corrections
  - Transparency in AI-assisted development

- **[AI Safety Guidelines](AI_SAFETY_GUIDELINES.md)** (127 lines)
  - Safety practices for AI-assisted development
  - Privacy and data protection measures
  - Verification processes and limitations

## Additional Resources

### Component-Specific Documentation
- **Backend Contract Testing**: `../backend/internal/contract/TESTING.md`
- **Backend Test Factories**: `../backend/internal/testfactory/TESTING.md`
- **E2E Tests with Playwright**: `../e2e/e2e/TESTING.md`

### Setup & Operations
- **Main README**: `../README.md` - Project overview
- **Setup Guide**: `../SETUP_README.md` - Installation and environment setup
- **Makefile**: `../Makefile` - All available commands and targets

## Documentation Stats

- **Total Documentation**: ~2,400 lines across 12 files
- **ADRs**: 1 (test strategy)
- **Technical Guides**: 4 (flake resistance, observability, AI notes, AI safety)
- **Component READMEs**: 3 (contract testing, test factories, E2E tests)

## Quick Reference

**Common Tasks:**
- Looking for test strategy? → [ADR-0001](adr/0001-test-strategy-and-systems-thinking.md)
- Test failing randomly? → [Flake Resistance](FLAKE_RESISTANCE.md)
- Test failing and can't figure out why? → [Observability Guide](OBSERVABILITY.md)
- Want to know what AI helped with? → [AI Notes](AI_NOTES.md)
- Need to understand AI safety practices? → [AI Safety Guidelines](AI_SAFETY_GUIDELINES.md)

---

*Last updated: October 2025*
