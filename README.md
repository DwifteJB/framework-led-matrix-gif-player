
# Super simple gif player for framework led matrix

  Releases are found in the actions tab :)

## How to use
Create a gif that is 34x9 and split it into seperate files, renaming them to {int}.{ext} so e.g 1.png, 2.png, 3.png, ...
Place them into a folder called split, in the same directory (or run the tool with -f/--folder {folder} to use that folder instead)
You can change the speed by specifying a --speed/-s in the cli (default of 350ms), the --speed will use ms.

## How to build
```
go install
go build .
```
