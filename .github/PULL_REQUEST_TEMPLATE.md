# Pull Request

## Description
Brief description of the changes in this PR.

## Type of Change
Please mark the relevant option:
- [ ] 🐛 Bug fix (non-breaking change which fixes an issue)
- [ ] ✨ New feature (non-breaking change which adds functionality)
- [ ] 💥 Breaking change (fix or feature that would cause existing functionality to not work as expected)
- [ ] 📚 Documentation update
- [ ] 🎨 Code style/formatting changes
- [ ] ♻️ Refactoring (no functional changes)
- [ ] ⚡ Performance improvements
- [ ] 🧪 Tests (adding or updating tests)
- [ ] 🔧 Build/CI changes

## Changes Made
### Services Affected
- [ ] Order Service
- [ ] Payment Service
- [ ] Inventory Service
- [ ] Saga Orchestrator
- [ ] Elasticsearch Service
- [ ] Infrastructure/Docker

### Specific Changes
- List the main changes made
- Include any new files created
- Mention any files deleted or moved

## Testing
### Test Coverage
- [ ] Unit tests added/updated
- [ ] Integration tests added/updated
- [ ] Manual testing completed
- [ ] All existing tests pass

### Test Instructions
1. Step-by-step instructions for testing the changes
2. Expected behavior
3. Any specific scenarios to test

## Saga Pattern Impact
If this change affects the saga pattern implementation:
- [ ] No impact on saga flow
- [ ] New saga steps added
- [ ] Compensation logic modified
- [ ] State transitions updated
- [ ] Event schema changes

### Saga Flow Changes
If applicable, describe how this affects:
- Orchestrator logic
- Event handling
- Compensation scenarios
- State persistence

## Documentation
- [ ] README updated (if needed)
- [ ] API documentation updated
- [ ] Architecture docs updated
- [ ] Code comments added
- [ ] CHANGELOG updated

## Backward Compatibility
- [ ] This change is backward compatible
- [ ] This change requires migration steps
- [ ] Breaking changes documented

## Deployment Notes
Any special deployment considerations:
- Database migrations needed?
- Environment variable changes?
- Docker image updates required?
- Configuration changes needed?

## Research Impact
If this change affects the research template:
- How does this improve the template as a learning tool?
- Any impact on the academic value?
- Does this affect reproducibility of research results?

## Related Issues
- Closes #(issue number)
- Related to #(issue number)

## Screenshots/Logs
If applicable, add screenshots or log outputs that demonstrate the change.

## Checklist
- [ ] My code follows the existing code style
- [ ] I have performed a self-review of my code
- [ ] I have commented my code, particularly in hard-to-understand areas
- [ ] I have made corresponding changes to the documentation
- [ ] My changes generate no new warnings or errors
- [ ] I have added tests that prove my fix is effective or that my feature works
- [ ] New and existing unit tests pass locally with my changes
- [ ] I have checked that this doesn't break the docker-compose setup
- [ ] I have tested the saga pattern flows affected by my changes

## Additional Notes
Any additional information that reviewers should know about this PR.