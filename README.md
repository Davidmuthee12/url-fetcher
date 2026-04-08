# Go Concurrent URL Fetcher

A small project for practicing Go concurrency using goroutines, channels, and wait groups.

This program simulates fetching several URLs concurrently and reports how long each one took to complete.

## Concepts Practiced

- Goroutines
- Channels
- WaitGroups
- Concurrent execution
- Sending data between goroutines

## How It Works

1. A list of URLs is created.
2. A goroutine is started for each URL.
3. Each goroutine simulates fetching the URL by waiting for 2 seconds.
4. When finished, the goroutine sends a `Result` back through a channel.
5. The main goroutine listens on the channel and prints the results.
6. Once all goroutines finish, the channel is closed.

## Project Structure

```text
.
├── main.go
└── README.md
```
