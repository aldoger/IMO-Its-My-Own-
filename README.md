# IMO Tool

IMO Tool is a command-line application for uploading, storing, and sharing files through the IMO Storage Server. It provides a simple CLI interface for interacting with the storage backend, making it easy to upload files and manage them from the terminal.

This repository contains both the client and server components:

- **`cmd_tool/`** – The command-line client used to interact with the storage server.
- **`server_storage/`** – The backend server responsible for storing and serving uploaded files.

## Features

- 📤 Upload files to the storage server
- 🔗 Share uploaded files
- 🖥️ Lightweight command-line interface

## Project Structure

```text
.
├── cmd_tool/          # CLI application
├── server_storage/    # File storage server
└── README.md
```

## Commands

```text
Usage: imo-tool <command> [options]

Commands:
  help        Show this help message
  version     Show the application version
  hello       Test connectivity with the IMO Storage Server
  upload      Upload a file to the server

Options:
  --<key> <value>   Pass a named flag
```

## Examples

Display the help message:

```bash
imo-tool help
```

Display the application version:

```bash
imo-tool version
```

Test the connection to the server:

```bash
imo-tool hello
```

Upload a file:

```bash
imo-tool upload --file ./example.pdf
```

> **Note:** The exact options for each command may evolve as the project grows.

## Components

### `cmd_tool`

The CLI client responsible for:

- Parsing command-line arguments
- Sending requests to the storage server
- Uploading files
- Displaying responses to the user

### `server_storage`

The storage backend responsible for:

- Receiving uploaded files
- Persisting file metadata
- Managing file sharing
- Serving uploaded content

## Building

Build the CLI:

The command line app uses cmake as builder. 

Build the server:

```bash
cd server_storage
docker build .
```

## License

This project is licensed under the MIT License.