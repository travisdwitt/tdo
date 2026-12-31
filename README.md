<img width="394" height="292" alt="image_8097a373e589505f" src="https://github.com/user-attachments/assets/d5a53940-c07d-40eb-8144-d931d6c3a6db" />


## build or install

```bash
make          # build ./tdo
make run      # build ./tdo and run it, without installing
make install  # install with go install
```

## config

First run will ask if you want tdo to automatically create
`~/.tdo`. If you select `Y`, it is populated with empty `tdo.txt`,
`fin.txt`, and `.tdorc` files.

Press `N` to keep your files in another directory; tdo will ask
where it is and store that location in your `.tdorc`config.

tdo's file format is plaintext and inspired by todo.txt, but adds
a couple of features. This means tdo can't directly read/write
existing todo.txt files, but if your directory has `todo.txt` or
`done.txt` files tdo will ask to convert them. Copies are saved
to `todotxt_backup/` in the same directory then the originals are
renamed to `tdo.txt` and `fin.txt` then converted.

To reconfigure tdo, delete `~/.tdo/.tdorc`.

## keys

#### todo

| key     | action                                            |
| ------- | ------------------------------------------------- |
| `enter` | open selected task                                |
| `a`     | add a new task                                    |
| `e`     | edit selected task                                |
| `f`     | finish selected task                              |
| `p`     | cycle task priority from A - D or none            |
| `r`     | cycle recurrence: day, week, month, year, none; type a number first for every n |
| `d`     | set a task's due date                             |
| `D`     | delete selected task                              |
| `/`     | fuzzy search                                      |
| `tab`   | switch to done list, `shift+tab` to calendar      |
| `q`     | quit, after `Y` to confirm                        |

#### done

| key     | action                     |
| ------- | -------------------------- |
| `enter` | open selected task         |
| `e`     | edit selected task         |
| `u`     | restore task to todo list  |
| `D`     | delete selected task       |
| `/`     | fuzzy search               |
| `tab`   | switch to calendar         |
| `q`     | quit, after `Y` to confirm |

#### calendar

| key             | action                                     |
| --------------- | ------------------------------------------ |
| `h` `j` `k` `l` | move by day or week, arrows work too       |
| `K` `J`         | previous or next month                     |
| `pgup` `pgdn`   | same, as do `shift+up` and `shift+down`    |
| `Y`             | choose a year                              |
| `T`             | jump to today                              |
| `a`             | add a task due on the highlighted day      |
| `enter`         | select the day, again to open a task       |
| `j` `k`         | choose a task in the selected day          |
| `e` `f` `D`     | edit, finish or delete the task            |
| `/`             | fuzzy search, highlighting matches         |
| `esc`           | deselect the day, or clear the search      |
| `tab`           | switch to todo list                        |

## usage

### file format

```
(B) c:2026-09-16 d:2026-09-21
@some-category,some-other-category
+some-tag,some-other-tag
This is the task title and in a todo.txt file would be the task.
>This is additional context. You can put whatever else you want here.
>Useful for storing addresses, phone numbers, or whatever else might not fit
>in the title.
---
```

| line  | content                                            |
| ----- | -------------------------------------------------- |
| first | `x (A) c:date d:date f:date r:1d`, space separated |
| `@`   | optional, comma separated                          |
| `+`   | optional, comma separated                          |
| title | one line                                           |
| `>`   | optional notes, any number of lines                |

`x` marks a done task, `c` is created, `d` is due, `f` is finished and
`r` is recurrence (a number from 1 to 999 then `d`, `w`, `m` or `y`, such as `2w`).

In the editor, `r` in normal mode cycles recurrence the same way, and `p` cycles priority when the priority field is highlighted. Calendar tasks that recur are marked `↻`.
