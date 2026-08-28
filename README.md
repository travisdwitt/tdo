# tdo

`tdo` is a todo.txt inspired todo list tracker.

## build or install

```bash
go build -o tdo

or

go install tdo
```

## config

First run will ask if you want tdo to automatically create a
new directory (called `.tdo`). If you select `Y`, the directory
will be created at `~/.tdo` and populated with empty `todo.txt`
and `done.txt` files.

If you already have `todo.txt` and `done.txt` files in some other
directory, press `n` and tdo will ask you where your `todo.txt`
and `done.txt` files are located. This will create a `~/.tdorc`
file instead of a `~/.tdo` directory, and in the file `todo_directory`
will be set to your custom location.

To reconfigure tdo, just delete the `~/.tdorc` file or `~/.tdo` directory.

## keys

#### todo

| key   | action                                            |
| ----- | ------------------------------------------------- |
| `a`   | add a new task                                    |
| `e`   | edit selected task                                |
| `x`   | complete selected task                            |
| `p`   | cycle task priority from A - D or none            |
| `r`   | set task as recurring form 1 day - 1 year or none |
| `d`   | set a task's due date                             |
| `D`   | delete selected task                              |
| `/`   | fuzzy search                                      |
| `tab` | switch to done list                               |
| `q`   | quit                                              |

#### done

| key   | action                    |
| ----- | ------------------------- |
| `u`   | restore task to todo list |
| `D`   | delete selected task      |
| `/`   | fuzzy search              |
| `tab` | switch to todo list       |
| `q`   | quit                      |

## usage

### projects and categories

- A single setence represents a single task.
- Use `+` and `@` to add additional context.

For example: "@garage +clean take boxes to recycling" adds a task
to a project (garage) with a category of "clean".

### recurring tasks

Recurring tasks automatically set a due date to 1 day/week/month/year
after the created date of the task. Completing a task automatically
creates a new task with a due date one day/week/month/year from the
previous due date. You can set a custom due date by pressing `d` once
you have labeled the task as recurring and it will use your custom
date as the new "previous" due date when auto-creating new tasks.
