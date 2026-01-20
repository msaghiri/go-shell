# Go Shell

A minimal shell implementation in Go supporting built-in commands and external program execution.

## Features
- Built-in commands: `cd`, `pwd`, `echo`, `type`, `exit`
- Custom parser handling quoted arguments and whitespace
- External program execution via Go's `os` package

## Usage
```bash
go run main.go
```

Or build and run:
```bash
go build -o shell
./shell
```
