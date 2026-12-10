# booking_app_by_go

## Overview
A simple Go application project.

## Prerequisites
- Go 1.27.4 or later (specified in go.mod)

## Running the Project

### Option 1: Run directly with `go run`
```powershell
go run main.go
```

### Option 2: Build and run the executable
```powershell
go build -o booking_app main.go
.\booking_app.exe
# Or on Linux/Mac:
# go build -o booking_app main.go
# ./booking_app
```

### Option 3: Using go run with modules
```powershell
go mod tidy
go run .
```

### Option 4: Using Makefile
```powershell
make run
```

### Option 5: Using run.bat (Windows)
```powershell
.\run.bat
```

### Option 6: Using air (Go auto-reload during development)
[air](https://github.com/cosmtrek/air) automatically rebuilds and restarts your Go app when files change.

1. Install air: `go install github.com/air-verse/air@latest`
2. Run with air: `air`
3. The app will automatically rebuild and restart when you save changes

```powershell
air
```

## Project Structure
- `go.mod` - Module definition (Go 1.27.4, module name: `booking_app_by_go`)
- `main.go` - Main entry point with a simple "hello world" program
- `JULES_REPORT.md` - Project status report

## Dependencies
Currently, there are no external dependencies. The module has no third-party imports.