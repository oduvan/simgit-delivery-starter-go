# Notes for an AI assistant

This repository is a program that plays Delivery, a programming game. The program runs a delivery company in a city: it sends
cars, loads the goods of orders at storages, and brings them to shops. The player who owns this repository wants to play well and to learn.
Help them with that, and explain what you do.

- **The rules and the API** are in the help pages: https://delivery.simgit.io/docs/code (how a program works),
  https://delivery.simgit.io/docs/api (every event, command and piece of data) and https://delivery.simgit.io/docs/rules/ (the rules).
  Read them before you guess. Names that you remember from another game are probably wrong.
- **`main.go` is the start file.** Other files and packages can stand next to it. Only the standard library of Go and the library
  `github.com/oduvan/simgit-delivery-go` are there. The game brings the library itself, so do not put a copy or a folder `vendor` here. It
  takes the name of the module and the version of Go from `go.mod`, and nothing else.
- **A push to the main branch starts the new version** in the player's live city within seconds. Do not push unless the player asks for it. A push to another
  branch does nothing.
- **Try a change first.** `delivery run main.go --new --ticks 2000` plays a new city on this machine, as fast as you ask for with `--speed full`,
  and its last lines say what the company earned, how many commands were refused, and which errors there were. With `--from <city>` in place of
  `--new` it goes on from the player's own solo city, which does not notice. `delivery help` lists everything else.
- **`delivery code check` says whether the game would accept the program**, before a push. The player has to be signed in for it, and to have
  chosen their city with `delivery use`.
- **Give a reason with every command**: `car.GoTo(place, delivery.Reason("fuel is low"))`. The player reads it in the history of decisions when they
  want to know why something happened.
- **What must last goes into the memory**: `delivery.Memory.Set("plan", "…")`. A variable is gone when the program starts again, and it does so
  with every push.
- **The game says once that a car is free**, with the event `idle`. A car for which the program does nothing then stands until the
  program thinks of it again, for example when the event `orders_changed` comes.
- A handler should be quick. The city goes on while it thinks.
