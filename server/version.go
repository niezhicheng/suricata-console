package main

// Version is set at build time via -ldflags "-X main.Version=..."
var Version = "0.1.0"

// Commit is optional git commit hash injected at build time.
var Commit = "unknown"
