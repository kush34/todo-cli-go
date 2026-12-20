# todo-cli-go

A small command-line todo manager written in Go. It keeps a list of todos in a
local `todos.json` file and displays them in a table, making it a lightweight way
to track tasks without leaving the terminal.

Each invocation loads the todos, performs one action, and saves the updated list
back to disk.

## Features

- **Add** a todo with a title.
- **List** all todos in a table, including their index, title, completion
  status, creation time, and completion time.
- **Edit** the title of an existing todo.
- **Toggle** a todo between completed and not completed.
- **Delete** a todo by its index.
- **Persist** todos automatically in `todos.json` in the current directory.

## Requirements

- [Go](https://go.dev/) 1.25.2 or newer (see `go.mod`).

## Build and run

Run the CLI directly from the repository:

```sh
go run . -list
```

Or build a binary and run it:

```sh
go build -o todo-cli .
./todo-cli -list
```

## Usage

Add a todo:

```sh
go run . -add "Buy milk"
```

List all todos:

```sh
go run . -list
```

The list is printed as a table:

```text
#  Title       Completed  Created At               Completed At
0  Buy milk    X
1  Walk dog    *          Mon, 10 Oct 2025 ...     Mon, 10 Oct 2025 ...
```

Indices shown in the `#` column are zero-based. Use them with `-edit`,
`-toggle`, and `-del`.

Edit a todo's title by index. The index and the new title are separated by a
colon:

```sh
go run . -edit "0:Buy oat milk"
```

Toggle a todo's completed state:

```sh
go run . -toggle 0
```

Delete a todo:

```sh
go run . -del 0
```

## Flags

| Flag        | Type    | Default | Description                                                        |
| ----------- | ------- | ------- | ------------------------------------------------------------------ |
| `-add`      | string  | `""`    | Add a new todo with the given title.                               |
| `-list`     | bool    | `false` | List all todos.                                                    |
| `-edit`     | string  | `""`    | Edit a todo using `index:new_title`.                                |
| `-toggle`   | int     | `-1`    | Toggle the completed state of the todo at the given index.         |
| `-del`      | int     | `-1`    | Delete the todo at the given index.                                |

Only one action is performed per invocation. Flags are checked in the order
`-list`, `-add`, `-edit`, `-toggle`, `-del`; pass just one action flag at a time.
Running the program without an action prints `Invalid command`.

## Storage

Todos are read from and written to `todos.json` in the working directory. The
file is created automatically the first time the CLI runs if it does not already
exist. Because the file is resolved relative to the working directory, run the
CLI from the same directory if you want to use the same todo list.

The file is human-readable JSON, so it can also be edited manually:

```json
[
  {
    "Title": "Buy Milk",
    "Completed": true,
    "CreatedAt": "2025-10-10T02:58:24.4808749+05:30",
    "CompletedAt": "2025-10-10T02:58:45.4922679+05:30"
  }
]
```

## Notes

- Todo indices are zero-based and must match the `#` column from `-list`.
- `-edit` requires the `index:new_title` format. The title may itself contain
  colons; everything after the first colon is used as the new title.
- Invalid indices print `invalid index`, and a malformed `-edit` value exits with
  an error.
- In the `Completed` column, `X` means not completed and `*` means completed.
