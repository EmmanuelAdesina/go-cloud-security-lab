# 📓 Personal Notes — Building Log Analyzer

*A learning journal, not a spec. This is the messier, honest version of the engineering story — what actually clicked, what didn't, and what I'd do differently next time.*

---

## 🌱 Why I built this

I wanted something small enough to finish, but real enough to teach me how production Go code is actually structured — not just "print hello world," but a tool with file I/O, parsing, error handling, and a CLI someone could genuinely use. Log analysis felt like a good fit: security-adjacent, practical, and easy to scope.

---

## 💡 What I learned

### 1. Splitting files isn't just tidiness — it's a mental model
Before this project, I would've dumped everything into one `main.go`. Separating `parser.go`, `analyzer.go`, and `report.go` forced me to actually think in terms of *stages* instead of one long script. It made the whole thing feel less like "a script that logs stuff" and more like a small pipeline.

### 2. `main()` should barely do anything
I didn't expect this one to stick with me, but it did: **Go won't let you unit-test `main()` directly**. That single limitation reshaped how I write every program now — `main()` just wires things together and calls `Run()`, and `Run()` is where the real logic (and the real tests) live.

### 3. Error wrapping (`%w`) felt like a superpower once it clicked
I genuinely didn't understand the difference between:
```go
return fmt.Errorf("invalid timestamp")
```
and
```go
return fmt.Errorf("invalid timestamp: %w", err)
```
for longer than I'd like to admit. The `%w` version preserves the *original* error so a caller can use `errors.Is()` / `errors.As()` on it later. Once I actually tried breaking it and printing the error chain, it made sense — but the "why does this matter" took real experimentation, not just reading docs.

### 4. `defer` is a habit, not an afterthought
I forgot `defer file.Close()` exactly once, ran the program dozens of times in a loop while testing, and only noticed something was off when I got weird OS-level file errors. Now I place `defer` on the line immediately after any resource is opened, no exceptions.

### 5. Small, boring decisions add up to "production-ready"
Nothing in this project is clever. That was actually the lesson: hardcoding the severity order, keeping functions short, and resisting the urge to add a config system on day one — those unglamorous choices are what made the thing feel stable and finished instead of half-built.

---

## 😵 Where I got genuinely confused

Being honest about this part matters more than pretending it was smooth.

- **Why separate "parsing" from "analyzing" at all?** Early on this felt like overkill for such a small tool. It only made sense once I imagined adding a second output format (JSON/CSV) — I realized I'd have to touch parsing logic if it weren't separated. That's when "single responsibility" stopped being a buzzword and started being something I could feel the benefit of.
- **Error handling philosophy.** Coming from languages with exceptions, Go's `(result, error)` return pattern felt clunky and repetitive at first — like I was writing `if err != nil` everywhere. It took a while to appreciate that this repetition is the point: nothing fails silently, and every call site has to consciously decide what to do with an error.
- **How much structure is "enough"?** I went back and forth on whether 6 files for a tool this size was reasonable or overengineered. I landed on: it's fine, *because* each file stayed under ~40 lines. If they'd ballooned, I'd have reconsidered.
- **Severity ordering.** Hardcoding `ERROR → WARNING → INFO → DEBUG` bugged me for a bit — it felt like a "magic" decision buried in code. I eventually just accepted it as a v1.0 trade-off and left a note for myself to make it configurable later, instead of solving a problem I didn't have yet.

---

## 🧭 What I'd do differently next time

- Write the test files *alongside* each stage instead of after finishing the whole pipeline — I bolted testing on late and it made me second-guess earlier design choices.
- Sketch the "future roadmap" table *before* writing code, not after — it would've saved me from a couple of structural decisions I mildly regret.
- Spend less time worrying about "is this too simple" — simplicity turned out to be the actual feature, not a placeholder for something more complex later.

---

## 🏁 Where this leaves me

This project didn't teach me Go syntax so much as it taught me *judgment* — when to split code, when a pattern is worth the extra verbosity, and when to stop myself from solving problems I don't have yet. That's the part I'm actually proud of, more than the tool itself.

Next project, I want to push further: real concurrency, maybe streaming input instead of reading a whole file at once. But this one did exactly what a first "real" project should do — it made the next one easier to imagine.
