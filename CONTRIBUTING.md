# Contributing to Microservices Saga Pattern Template

Thank you for your interest in contributing to this research template! This project serves both academic and practical purposes, so contributions should align with both goals.

## 🎯 Contribution Goals

This template aims to:
- **Advance Research** - Support academic study of distributed transaction patterns
- **Enable Learning** - Help developers understand saga pattern implementation
- **Provide Production Value** - Offer real-world applicable patterns and code

## 🚀 Getting Started

### Prerequisites
- **Go 1.23+** - Latest stable version
- **Docker & Docker Compose** - For local development
- **Make** - For build automation (or use `make.bat` on Windows)

### Setup Development Environment
```bash
# Clone the repository
git clone https://github.com/arifnurdiansyah92/order-with-saga.git
cd order-with-saga

# Install dependencies
make install

# Start development environment
make dev

# Run tests
make test

# Check code quality
make lint
```

## 📋 Contribution Types

### 🐛 Bug Fixes
- Fix saga orchestration issues
- Resolve data consistency problems
- Address performance bottlenecks
- Correct documentation errors

### ✨ Features
- New saga pattern variations
- Additional microservices examples
- Enhanced monitoring capabilities
- Improved testing frameworks

### 📚 Documentation
- Architecture explanations
- Tutorial improvements
- API documentation
- Research context additions

### 🧪 Testing
- Unit test coverage
- Integration test scenarios
- Performance benchmarks
- Chaos engineering tests

## 🏗️ Development Workflow

### 1. Issue Discussion
- Check existing issues first
- Create issue for new features/bugs
- Discuss approach with maintainers
- Get agreement on implementation plan

### 2. Development
- Fork the repository
- Create feature branch: `git checkout -b feature/amazing-feature`
- Follow coding standards (see below)
- Write/update tests
- Update documentation

### 3. Testing
```bash
# Run all tests
make test

# Run integration tests
make test-integration

# Run linting
make lint

# Check test coverage
make coverage
```

### 4. Submission
- Commit with descriptive messages
- Push to your fork
- Create Pull Request
- Respond to review feedback

## 📏 Code Standards

### Go Code Style
- Follow standard Go conventions (`gofmt`, `golint`)
- Use meaningful variable and function names
- Add comments for complex logic
- Handle errors appropriately

```go
// Good - Clear function with error handling
func (o *Orchestrator) ProcessSaga(sagaID string) error {
    saga, err := o.repository.FindBySagaID(sagaID)
    if err != nil {
        return fmt.Errorf("failed to find saga %s: %w", sagaID, err)
    }
    
    return o.executeStep(saga)
}

// Avoid - Unclear naming and poor error handling
func (o *Orchestrator) do(id string) error {
    s, _ := o.repo.find(id)
    o.exec(s)
    return nil
}
```

### Saga Pattern Guidelines
- **Idempotency** - All operations must be idempotent
- **Compensation** - Every action needs compensation logic
- **State Management** - Clear state transitions
- **Event Ordering** - Maintain event sequence integrity

### Database Guidelines
- Use transactions appropriately
- Handle connection pooling
- Implement proper cleanup
- Consider data migration needs

### API Design
- RESTful endpoints where appropriate
- Consistent error responses
- Proper HTTP status codes
- Clear request/response formats

```go
// Good - Consistent error response
type ErrorResponse struct {
    Error   string `json:"error"`
    Code    string `json:"code"`
    SagaID  string `json:"sagaId,omitempty"`
    Details interface{} `json:"details,omitempty"`
}

// Good - Clear endpoint structure
// POST /api/orders - Create order
// GET /api/orders/{id} - Get order
// PUT /api/orders/{id} - Update order
```

## 🧪 Testing Guidelines

### Unit Tests
- Test individual functions/methods
- Mock external dependencies
- Cover happy path and error cases
- Aim for >80% coverage

```go
func TestSagaOrchestrator_StartSaga(t *testing.T) {
    tests := []struct {
        name        string
        orderEvent  OrderCreatedEvent
        expectError bool
        expectState SagaStep
    }{
        {
            name: "successful saga start",
            orderEvent: OrderCreatedEvent{
                SagaID: "test-saga",
                OrderID: "test-order",
                // ... other fields
            },
            expectError: false,
            expectState: SagaStarted,
        },
        // ... more test cases
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            orchestrator := NewOrchestrator(mockRepo, mockRedis)
            saga, err := orchestrator.StartSaga(tt.orderEvent)
            
            if tt.expectError {
                assert.Error(t, err)
                return
            }
            
            assert.NoError(t, err)
            assert.Equal(t, tt.expectState, saga.CurrentStep)
        })
    }
}
```

### Integration Tests
- Test service interactions
- Use real databases (with cleanup)
- Verify saga flows end-to-end
- Test failure scenarios

### Performance Tests
- Measure saga execution time
- Test under load conditions
- Monitor resource usage
- Validate scalability claims

## 📖 Documentation Standards

### Code Documentation
```go
// ProcessPayment handles payment processing for a saga step.
// It validates the payment request, processes the transaction,
// and publishes the appropriate event based on the result.
//
// Returns PaymentProcessedEvent on success or PaymentFailedEvent on failure.
func (p *PaymentService) ProcessPayment(cmd ProcessPaymentCommand) error {
    // Implementation...
}
```

### Architecture Documentation
- Use Mermaid diagrams for workflows
- Explain design decisions
- Document trade-offs
- Provide examples

### API Documentation
- Document all endpoints
- Provide request/response examples
- Explain error codes
- Include authentication details

## 🔍 Review Process

### Automated Checks
All PRs must pass:
- [ ] Go build succeeds
- [ ] All tests pass
- [ ] Linting checks pass
- [ ] Security scans pass
- [ ] Coverage requirements met

### Manual Review
Reviewers will check for:
- [ ] Code follows project patterns
- [ ] Tests cover new functionality
- [ ] Documentation is updated
- [ ] Saga pattern correctness
- [ ] Performance implications
- [ ] Breaking change assessment

### Research Review
For research-related changes:
- [ ] Aligns with paper methodology
- [ ] Maintains academic rigor
- [ ] Doesn't break reproducibility
- [ ] Adds value for researchers

## 🎓 Research Contributions

### Academic Standards
- Follow established research methodologies
- Cite relevant papers and sources
- Maintain reproducible results
- Document experimental procedures

### Research Documentation
When adding research features:
- Explain theoretical background
- Document experimental setup
- Provide performance metrics
- Include statistical analysis

### Citation Requirements
For significant contributions, please:
- Reference original research papers
- Credit related work appropriately
- Link to relevant academic resources

## 🌟 Recognition

### Contributor Recognition
- Contributors listed in README
- Significant contributions noted in releases
- Research contributions acknowledged in academic contexts

### Academic Credit
- Research contributors invited to co-author papers
- Conference presentation opportunities
- Academic collaboration possibilities

## 🚫 What Not to Contribute

### Avoid These Changes
- Breaking existing saga flows without good reason
- Adding unnecessary complexity
- Hardcoding specific business logic
- Removing observability features
- Changes that break the template nature

### Security Considerations
- Don't commit secrets or credentials
- Don't add vulnerable dependencies
- Don't expose sensitive endpoints
- Don't weaken security measures

## 📞 Getting Help

### Discussion Channels
- **GitHub Issues** - Bug reports and feature requests
- **GitHub Discussions** - General questions and ideas
- **Pull Request Reviews** - Code-specific discussions

### Research Questions
For academic inquiries:
- Reference the [research paper](https://doi.org/10.31539/z8mxcf78)
- Contact maintainers for collaboration
- Join academic discussions in issues

### Mentorship
New contributors welcome! We provide:
- Code review feedback
- Architecture guidance
- Research methodology help
- Career development support

## 📄 License

By contributing, you agree that your contributions will be licensed under the MIT License.

## 🙏 Thank You

Every contribution helps advance both the practical implementation of saga patterns and academic research in distributed systems. Thank you for being part of this community!

---

**Questions?** Create an issue or start a discussion. We're here to help! 🚀