# 🤝 Contributing to Bolina Chat

Thanks for your interest in making Bolina even more hilariously wrong! This is a fun project, so feel free to get creative.

## How to Contribute

### 1. Fun Ideas to Implement

- **More Stupid Responses**: Add creative wrong answers in `internal/llm/llm.go`
- **Better UI**: Improve the design in the templates
- **New Features**:
  - Share chat sessions
  - Export chat history
  - Custom "stupidity levels"
  - Voice input (for even more confusion!)
  - Image generation (intentionally wrong)
- **Easter Eggs**: Hidden jokes and surprises
- **Localization**: Make Bolina wrong in multiple languages!

### 2. Getting Started

```bash
# Fork and clone the repo
git clone https://github.com/your-username/bolina-chat.git
cd bolina-chat

# Start development
make dev

# Make your changes
# Test them
# Commit with a funny message!
```

### 3. Code Style

- Keep it simple and readable
- Add comments for complex logic
- Use the existing patterns in the codebase
- Make sure it builds: `make build`

### 4. Adding Funny Responses

Edit `internal/llm/llm.go` and add to the `GetFallbackResponse` function:

```go
fallbacks := []string{
    "Your new funny response here!",
    "Another hilariously wrong answer!",
    // ... existing responses
}
```

### 5. Modifying the UI

- Templates are in `templates/`
- Colors are defined in `templates/base.html`
- Bolina colors: `#e680a5`, `#ffe0e4`, `#fff9fa`
- Keep the pink theme!

### 6. Testing

Since this is a joke project, testing is simple:

```bash
# Build the app
make build

# Run it
make dev

# Try it out in your browser
# If it's funny and works, it's good!
```

### 7. Submitting Changes

1. Make sure your code builds
2. Test it manually
3. Create a pull request with:
   - Description of what you changed
   - Why it's funny/useful
   - Screenshots if UI changes

## Ideas for New Features

### Easy:
- [ ] Add more fallback responses
- [ ] Improve error messages (make them funny!)
- [ ] Add loading animations
- [ ] Dark mode (but call it "wrong mode")

### Medium:
- [ ] Share chat sessions via link
- [ ] Export chat as PDF/JSON
- [ ] User profiles with avatars
- [ ] Chat session search
- [ ] Markdown support in messages

### Hard:
- [ ] Real-time chat with WebSockets
- [ ] Multiple Bolina personalities
- [ ] Voice input/output
- [ ] Image generation (intentionally wrong)
- [ ] Multi-language support

## Code of Conduct

This is a fun project! Keep it:
- Family-friendly (wrong answers but not offensive)
- Welcoming to all contributors
- Creative and funny
- Simple and maintainable

## Questions?

- Open an issue
- Start a discussion
- Or just submit a PR!

## License

MIT - Do whatever you want with this code!

---

Remember: The goal is to make people laugh! If your contribution is funny, creative, and doesn't break things, it's probably good! 🎀
