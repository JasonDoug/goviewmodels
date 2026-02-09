# Contributing to goviewmodels

First off, thank you for considering contributing to goviewmodels! It's people like you that make goviewmodels such a great tool.

## Code of Conduct

This project and everyone participating in it is governed by our Code of Conduct. By participating, you are expected to uphold this code.

## How Can I Contribute?

### Reporting Bugs

This section guides you through submitting a bug report for goviewmodels. Following these guidelines helps maintainers and the community understand your report, reproduce the behavior, and find related reports.

**Before Submitting A Bug Report**
- Check the existing issues to see if the problem has already been reported
- Determine which repository the problem should be reported in
- Perform a cursory search to see if the problem has already been reported

**How Do I Submit A (Good) Bug Report?**
Bugs are tracked as GitHub issues. Create an issue and provide the following information:
- Use a clear and descriptive title
- Describe the exact steps which reproduce the problem
- Provide specific examples to demonstrate the steps
- Describe the behavior you observed after following the steps
- Explain which behavior you expected to see instead and why
- Include details about your environment

### Suggesting Enhancements

This section guides you through submitting an enhancement suggestion for goviewmodels, including completely new features and minor improvements to existing functionality.

**Before Submitting An Enhancement Suggestion**
- Check the existing issues to see if the enhancement has already been suggested
- Determine which repository the enhancement should be suggested in

**How Do I Submit A (Good) Enhancement Suggestion?**
Enhancement suggestions are tracked as GitHub issues. Create an issue and provide the following information:
- Use a clear and descriptive title
- Provide a step-by-step description of the suggested enhancement
- Provide specific examples to demonstrate the steps
- Describe the current behavior and explain which behavior you expected to see instead
- Explain why this enhancement would be useful to most goviewmodels users

### Pull Requests

The process described here has several goals:
- Maintain goviewmodels' quality
- Fix problems that are important to users
- Engage the community in working toward the best possible goviewmodels
- Enable a sustainable system for goviewmodels' maintainers to review contributions

Please follow these steps to have your contribution considered by the maintainers:

1. Follow all instructions in the template
2. Follow the styleguides
3. After you submit your pull request, verify that all status checks are passing

While the prerequisites above must be satisfied prior to having your pull request reviewed, the reviewer(s) may ask you to complete additional design work, tests, or other changes before your pull request can be ultimately accepted.

## Styleguides

### Git Commit Messages

- Use the present tense ("Add feature" not "Added feature")
- Use the imperative mood ("Move cursor to..." not "Moves cursor to...")
- Limit the first line to 72 characters or less
- Reference issues and pull requests liberally after the first line

### Go Styleguide

All Go code should adhere to the standard Go style conventions:
- Follow the official [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- Use `gofmt` to format your code
- Use meaningful variable and function names
- Write comprehensive comments for exported functions and types
- Keep functions focused and small

### Documentation Styleguide

- Use Markdown for documentation
- Reference functions and variables using backticks
- Keep language clear and concise
- Include examples where appropriate

## Development Setup

1. Fork the repository
2. Clone your fork: `git clone https://github.com/yourusername/goviewmodels.git`
3. Create a branch for your feature: `git checkout -b feature/your-feature-name`
4. Make your changes
5. Run tests: `go test ./...`
6. Commit your changes: `git commit -am "Add some feature"`
7. Push to the branch: `git push origin feature/your-feature-name`
8. Create a new Pull Request

## Testing

- Write tests for new functionality
- Ensure all tests pass before submitting a pull request
- Run the test suite with `go test ./...`

## Questions?

Feel free to ask questions by creating an issue with the "question" label.