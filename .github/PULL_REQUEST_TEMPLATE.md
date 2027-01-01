## Summary
<!-- Briefly describe what this PR changes and why. -->

## Type of Change
- [ ] Bug fix
- [ ] New feature
- [ ] Performance / security improvement
- [ ] Documentation / CI

## Verification Checklist
- [ ] `go vet ./...` passes
- [ ] `go test ./... -count=1` passes
- [ ] `CGO_ENABLED=1 go test -race ./... -count=1` passes
- [ ] `cd web && npm run build` passes (if UI changed, with `i18n.en.ts` updated)
- [ ] Added/updated unit or regression tests covering the changes
