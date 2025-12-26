# Contributing to LinkedIn Automation Tool

Thank you for your interest in contributing to this educational project! This document provides guidelines for contributing.

## ⚠️ Important Reminder

This is an **educational project** designed to demonstrate browser automation techniques and anti-detection mechanisms. All contributions should maintain this educational focus.

## Code of Conduct

- Be respectful and constructive
- Focus on technical improvements
- Do not promote or encourage Terms of Service violations
- Maintain the educational nature of the project

## How to Contribute

### Reporting Bugs

If you find a bug, please open an issue with:
- Clear description of the problem
- Steps to reproduce
- Expected vs actual behavior
- Your environment (OS, Go version, etc.)
- Relevant log output

### Suggesting Enhancements

We welcome suggestions for:
- New anti-detection techniques
- Architecture improvements
- Better error handling
- Performance optimizations
- Documentation improvements

Please open an issue first to discuss major changes.

### Pull Request Process

1. **Fork the repository**
   ```bash
   git clone https://github.com/yourusername/linkedin-automation
   cd linkedin-automation
   ```

2. **Create a feature branch**
   ```bash
   git checkout -b feature/your-feature-name
   ```

3. **Make your changes**
   - Follow the existing code style
   - Add tests for new functionality
   - Update documentation as needed
   - Ensure all tests pass

4. **Commit your changes**
   ```bash
   git add .
   git commit -m "Add feature: description"
   ```

5. **Push to your fork**
   ```bash
   git push origin feature/your-feature-name
   ```

6. **Open a Pull Request**
   - Provide a clear description
   - Reference any related issues
   - Explain the changes and why they're needed

## Development Guidelines

### Code Style

- Follow Go standard formatting (`go fmt`)
- Use meaningful variable and function names
- Add comments for complex logic
- Keep functions focused and small

### Testing

- Write unit tests for new functions
- Ensure existing tests still pass
- Aim for good test coverage

Run tests:
```bash
go test ./...
```

### Documentation

- Update README.md for user-facing changes
- Add inline comments for complex code
- Update configuration examples if needed

### Commit Messages

Use clear, descriptive commit messages:

```
Add: New stealth technique for scroll behavior
Fix: Rate limiter not resetting hourly counter
Refactor: Simplify authentication flow
Docs: Update installation instructions
```

## Areas for Contribution

### High Priority

- [ ] Additional stealth techniques
- [ ] Comprehensive test coverage
- [ ] Performance optimizations
- [ ] Better error recovery
- [ ] Configuration validation

### Medium Priority

- [ ] CLI improvements
- [ ] Logging enhancements
- [ ] Database schema optimizations
- [ ] Code refactoring

### Low Priority

- [ ] Additional message templates
- [ ] UI/UX improvements
- [ ] Build script enhancements

## Testing Your Changes

Before submitting:

1. **Run all tests**
   ```bash
   make test
   ```

2. **Check formatting**
   ```bash
   make fmt
   ```

3. **Run the linter** (if available)
   ```bash
   make lint
   ```

4. **Build the project**
   ```bash
   make build
   ```

5. **Test functionality**
   - Test your changes in a safe environment
   - Verify no regressions

## Questions?

Feel free to open an issue for any questions or clarifications.

## License

By contributing, you agree that your contributions will be licensed under the same MIT License (Educational Use Only) that covers the project.

---

Thank you for helping improve this educational project! 🎓
