# AI Safety Guidelines

This document outlines the AI safety practices and privacy safeguards used throughout this SDET assessment. For detailed AI usage by step, see `AI_NOTES.md`.

## 🤖 AI Tools Used

### Primary Tool
- **Model**: Claude Sonnet 3.7 (via GitHub Copilot in VS Code)
- **Capabilities**: Code generation, file editing, terminal execution, semantic search
- **Context Window**: Full workspace access with file reading permissions

### Usage Pattern
- **Interactive Agent**: AI was used as an interactive coding assistant, not a batch code generator
- **Human-in-the-Loop**: Every AI suggestion was reviewed and approved before acceptance
- **Iterative Refinement**: AI outputs were iteratively improved through feedback loops

## 🔒 Privacy & Data Safety

### Data Classification
✅ **Safe for AI Processing:**
- Synthetic test data (fake crew names, starfleet emails)
- Public API patterns (REST, CRUD operations)
- Open-source libraries and frameworks
- Architecture patterns and best practices

❌ **Never Shared with AI:**
- Real user data or PII
- Production secrets or API keys
- Proprietary business logic
- Company-specific information

### Privacy Safeguards
1. **Synthetic Data Only**: All test data is fictional (Captain Kirk, USS Enterprise, etc.)
2. **No Secrets**: No environment variables, tokens, or credentials in codebase
3. **Public-Safe**: Entire codebase can be safely open-sourced
4. **No Telemetry**: Test data doesn't contain tracking or analytics

## ✅ Verification Process

### Every AI-Generated Change Was Verified Through:

1. **Compilation Check**
   ```bash
   go build ./...
   go vet ./...
   ```

2. **Test Execution**
   ```bash
   make test
   go test -race ./...
   ```

3. **Manual Code Review**
   - Read every line of AI-generated code
   - Verified logic correctness
   - Checked for security issues
   - Validated against project conventions

4. **Behavioral Testing**
   - Ran application locally
   - Tested features in browser
   - Validated API responses

5. **Documentation Accuracy**
   - Cross-referenced docs with implementation
   - Verified examples actually work
   - Caught "documentation theater" (fake examples in Step 7)

## 🚨 AI Limitations & Mitigations

### Known Limitations

| Limitation | Example | Mitigation |
|------------|---------|------------|
| **Can't see UI** | AI suggested wrong CSS selectors | Manual verification in running app |
| **Optimistic documentation** | AI wrote docs for unimplemented features | Brutal code reviews |
| **File corruption** | Multi-replace mangled imports | Prefer single-file edits |
| **Over-engineering** | AI suggested distributed tracing for single service | Push back on complexity |

### Red Flags That Trigger Manual Review

⚠️ **Immediately review when AI suggests:**
- Monkey patching or runtime reflection
- Complex abstractions for simple problems
- External dependencies without justification
- Security-sensitive code (auth, crypto, validation)
- Performance-critical paths (loops, database queries)
- Breaking changes to existing APIs

## 🎯 Best Practices

### DO ✅
- Provide full context before requesting code
- Use AI for boilerplate and repetitive tasks
- Request small, atomic changes
- Run tests after every AI change
- Do "brutal" code reviews to catch issues
- Document AI vs human contributions

### DON'T ❌
- Blindly trust AI-generated code
- Skip manual verification of tests
- Accept complex solutions without questioning
- Let AI make architectural decisions alone
- Merge without understanding the code
- Share sensitive data with AI

## ️ Safety Checklist

Before accepting AI-generated code:

- [ ] Code compiles without errors
- [ ] All tests pass (including race detection)
- [ ] Manual code review completed
- [ ] Logic is correct and maintainable
- [ ] No security vulnerabilities
- [ ] No sensitive data exposed
- [ ] Documentation matches implementation
- [ ] Changes are atomic and reversible
- [ ] I understand what the code does

---

**Last Updated**: October 5, 2025  
**Assessment**: SDET Take-Home (Galactic Crew Management)  
**AI Model**: Claude Sonnet 3.7 (GitHub Copilot)
