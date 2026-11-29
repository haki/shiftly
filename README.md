# Shiftly

A small Windows tool that tracks how much I actually work.

It checks every few seconds which window is in front and whether I'm at
the keyboard. Time in games or YouTube counts as a break, time away from
the PC counts as away, and everything else counts as work. At the end of
the day I can see where the time went.

## Example

```
> shiftly today
08:52 - 12:31  work    3h 39m
12:31 - 13:15  break     44m
13:15 - 18:02  work    4h 47m
Total work: 8h 26m
```

(This is the goal. It doesn't work yet.)

## Run

```
go run .
```

## Use the window code in your project

The `winapi` package works on its own:

```
go get github.com/haki/shiftly/winapi
```

## Todo

- [x] Print the active window title when it changes
- [x] Get the program name (exe) of the window
- [x] Add idle time (how long since the last key press or mouse move)
- [x] Save samples to a file, one file per day
- [ ] Mark windows as work or break using `rules.json`
- [ ] Turn samples into time blocks
- [ ] `shiftly today` and `shiftly week` reports
