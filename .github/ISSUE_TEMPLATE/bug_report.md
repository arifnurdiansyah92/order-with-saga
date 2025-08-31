---
name: Bug Report
about: Create a report to help us improve
title: '[BUG] '
labels: ['bug']
assignees: ''
---

## Bug Description
A clear and concise description of what the bug is.

## To Reproduce
Steps to reproduce the behavior:
1. Start the system with `make run`
2. Execute API call '...'
3. Check logs with '...'
4. See error

## Expected Behavior
A clear and concise description of what you expected to happen.

## Actual Behavior
What actually happened instead.

## Environment
- **OS**: [e.g. Windows 11, Ubuntu 22.04, macOS 13]
- **Docker Version**: [e.g. 24.0.5]
- **Go Version**: [e.g. 1.23.0]
- **Template Version**: [e.g. v1.0.0, commit hash]

## Logs
Please include relevant logs from:

<details>
<summary>Service Logs</summary>

```
Paste logs here from `make logs` or specific service logs
```
</details>

<details>
<summary>Docker Logs</summary>

```
Paste docker-compose logs here
```
</details>

## Configuration
- Did you modify any configuration files? Which ones?
- Are you using custom environment variables?
- Any changes to docker-compose.yml or kong.yml?

## Saga Context
If the bug is related to saga execution:
- **Saga ID**: [if available]
- **Order ID**: [if available]
- **Saga State**: [e.g. PaymentProcessing, StockReserving]
- **Expected Compensation**: [if compensation should have triggered]

## Additional Context
Add any other context about the problem here, such as:
- Screenshots of Grafana dashboards
- Network configuration
- Database state
- Recent changes made

## Checklist
- [ ] I have read the [troubleshooting guide](docs/TROUBLESHOOTING.md)
- [ ] I have checked existing issues
- [ ] I have included relevant logs
- [ ] I have provided steps to reproduce