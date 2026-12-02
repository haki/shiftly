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

`shiftly run` opens a live screen. The day, week or month report is on top. Below it are
today's programs, and in a browser each website gets its own line. Each line shows the rule that made it a break.
Recording goes on while the screen is open.

```
  WHAT                                TIME              COUNTS  WHY
  Code.exe                           1h 5m  ██████████  work    no rule
› GitHub               brave.exe       30m  ████        work    no rule
  YouTube              brave.exe       25m  ███         break   title contains "YouTube"
  steam.exe                            20m  ███         break   program steam.exe
 b make GitHub a break · new rule: title contains "GitHub"
```

The line above the keys says what the next key will do. If the new rule would
also catch other lines, it names them first, like `b make Google and Google Docs a break`.
Then `a` lets you narrow the rule before adding it.

| Key           | What it does                                        |
| ------------- | --------------------------------------------------- |
| `tab` / `1-3` | switch between today, week and month                |
| `↑` `↓`       | select a line                                       |
| `b`           | make the selected program or website a break        |
| `w`           | make it work again by removing its rule             |
| `u`           | undo the last rule change                           |
| `a`           | type a rule, starting from the selected name        |
| `r`           | switch between programs and rules                   |
| `q`           | quit and stop recording                             |

## Rules

Everything counts as work unless a rule says it's a break.
A rule is a program name ending in `.exe`, or any other text that appears in the window title.
Case doesn't matter. In a browser the browser's own name is left out of the title, so a
rule like `Google` doesn't match every Chrome window.

```
> shiftly apps
Code.exe                             50m  work
Go docs (chrome.exe)                 20m  work
YouTube (chrome.exe)                 15m  break  rule: YouTube
Discord.exe                           8m  work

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

### Things that shouldn't be recorded

Some windows don't belong in the log at all, like a private page. In `shiftly run`, select the
row and press `x`: after you confirm with `y`, its records are deleted from every day and it is
never recorded again. The same from the command line:

```
> shiftly hide Some Site
deleted 12 records of Some Site, it won't be recorded again

> shiftly unhide Some Site
Some Site is recorded again
```

A hide rule matches the same way a break rule does: a program name or text in the window title.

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
