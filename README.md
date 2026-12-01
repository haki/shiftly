# Shiftly

A small Windows tool that tracks how much I actually work.

It checks every few seconds which window is in front and whether I'm at
the keyboard. Time in games or YouTube counts as a break, time away from
the PC counts as away, and everything else counts as work. At the end of
the day I can see where the time went.

## Example

```
> shiftly today
08:52 - 12:31 work   3h 39m
12:31 - 13:15 break     44m
13:15 - 18:02 work   4h 47m

work 8h 26m break 44m away 0m
```

## Run

```
go build -o shiftly.exe
shiftly run      # start recording, leave it open
shiftly today    # today's blocks and totals
shiftly week     # work time per day this week
shiftly apps     # programs used today and how they count
```

While `shiftly run` is open, you can type any other command into the same window,
like `today` or `break Discord.exe`. Recording goes on in the background.

## Rules

Everything counts as work unless a rule says it's a break.
A rule is a program name ending in `.exe`, or any other text that appears in the window title.
Case doesn't matter.

```
> shiftly apps
Code.exe                     50m  work
chrome.exe                   20m  work
chrome.exe                   15m  break
Discord.exe                   8m  work

> shiftly break Discord.exe
Discord.exe now counts as a break

> shiftly break Prime Video
Prime Video now counts as a break

> shiftly work YouTube
YouTube now counts as work

> shiftly rules
away after 5m without input
break: steam.exe, Netflix, Twitch, Discord.exe, Prime Video
```

No input for 5 minutes counts as away. The rules are saved in `%AppData%\shiftly\rules.json`,
but you don't need to open it.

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
- [x] Mark windows as work or break using `rules.json`
- [x] Turn samples into time blocks
- [x] `shiftly today` and `shiftly week` reports
- [x] `shiftly apps` and commands to add or remove break rules
