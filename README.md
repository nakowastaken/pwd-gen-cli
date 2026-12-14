# Password Generator CLI

A simple, interactive command-line password generator written in Go.

It runs an interactive loop, asks how many passwords you want and how long each should be, then prints cryptographically secure random passwords to the console.

## Features

- Interactive prompts with sensible defaults (press Enter to accept)
- Generate any number of passwords in one go
- Configurable length (minimum 4 characters)
- Uses `crypto/rand` for cryptographically secure randomness
- Alphanumeric charset (lowercase, uppercase, digits)
- Type `0` to exit the loop

## Requirements

- Go 1.27 or later

## Installation

### From source

```bash
git clone https://github.com/nakowastaken/pwd-gen-cli.git
cd pwd-gen-cli
```

Build with [Task](https://taskfile.dev/):

```bash
task build          # both
task build:linux    # Linux only
task build:win      # Windows only
```

Or build directly with Go:

```bash
# Linux
GOOS=linux GOARCH=amd64 go build -o pwd-gen-sh .

# Windows
GOOS=windows GOARCH=amd64 go build -o pwd-gen.exe .
```

### Run directly

```bash
go run .
```

## Usage

Run the built binary:

```bash
# Linux
./pwd-gen-sh

# Windows
pwd-gen.exe
```

The tool will prompt you for input:

```
How many passwords do you want to generate? (default: 1, input '0' to exit) >
```

Press Enter to use the default value (`1`), or type a number.

```
How long should the password(s) be? (min: 4, default: 16) >
```

Press Enter for the default length (`16`), or specify your own. After that, the requested passwords are printed to the console and the loop starts over. Enter `0` on the first prompt to quit.

### Example

```
$ ./pwd-gen-sh
How many passwords do you want to generate? (default: 1, input '0' to exit) > 3
How long should the password(s) be? (min: 4, default: 16) > 20
Xk9aQz2pLm5vRc7dWn1e
fBw4Tq8hJx3yZa6uCv2p
Np7mDs4Wq2xZr9cVb1tY
How many passwords do you want to generate? (default: 1, input '0' to exit) > 0
Exiting...
```

## Project structure

```
pwd-gen-cli/
├── main.go       # entry point, prompts, and password generation logic
├── go.mod        # module definition
├── Taskfile.yml  # build tasks
├── LICENSE
└── README.md
```

## License

This project is licensed under the [MIT License](LICENSE).
