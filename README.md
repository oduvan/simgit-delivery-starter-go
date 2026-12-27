# My delivery company

This program runs my company in [Delivery](https://delivery.simgit.io), a programming game. The company has cars in a city that never
stops. Shops order goods, my program sends the cars, and every delivery brings money.

## How it works

- **`main.go` is the program.** The game calls the functions that are named in `main` when something happens, for example when a car has nothing to do.
- **A push to the main branch starts the new version.** The game looks at the program first. When something is wrong with it, the old version
  goes on, and the city page says what is wrong and in which line.
- **Now it does one small thing:** it sends the car to the nearest storage, and writes a line into the log. The rest is yours to
  write. [First steps](https://delivery.simgit.io/docs/first-steps) goes on from here to a car that earns money.

## Watching it

Open the city on [delivery.simgit.io](https://delivery.simgit.io). The map shows the cars. The panel **Decisions** shows what the program was told, what it
decided and why, and the panel **Log** what it wrote.

## Trying it on my own machine

With [the tool of the game for the terminal](https://delivery.simgit.io/docs/cli) and Go 1.24 or newer:

```
delivery run main.go --new --open
```

This plays a new city on my machine, with its page in the browser. Nothing of it touches the real city.

In VS Code, **F5** does the same with a debugger: put a red dot next to a line of `main.go`, and the program stops there. The city
waits. It needs the extension "Go", which VS Code offers when this folder is opened.

## Reading more

- [Writing code](https://delivery.simgit.io/docs/code): how a program lives, what it can read, and its memory
- [API reference](https://delivery.simgit.io/docs/api): every event, command and piece of data
- [The rules](https://delivery.simgit.io/docs/rules/): orders, cars and money
- [When something goes wrong](https://delivery.simgit.io/docs/trouble)
