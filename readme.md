📝 Go SQLite Task Manager
A robust Command Line Interface (CLI) application built with Go to manage daily tasks. This project showcases the transition from basic in-memory state management to a persistent, database-driven architecture using the Repository Pattern.

🚀 Why I Built This
This project was born out of a desire to become proficient in golang. 
My goal was to understand how to manage state correctly in Go, specifically:
Implementing Persistence: Moving from local JSON files to a relational database (SQLite).
Mastering Pointers: Ensuring efficient memory usage by passing data by reference rather than value.
Architecture: Structuring code into a "Repository" to separate database logic from the application loop.

✨ Features
Persistent Storage: Tasks remain saved even after closing the terminal.
Toggle Completion: Easily switch tasks between "In Progress" and "Finished."
Auto-Incrementing IDs: Robust ID management that prevents duplication during deletion.
Clean CLI Interface: Simple numerical commands for high-speed task management.

🛠️ Tech Stack
Language: Go (Golang)
Database: SQLite3 (CGO-free driver)
Dependencies:
://github.com — Modern, high-performance SQLite driver.
bufio, os, sql — Standard Library.

⚙️ Installation & Usage
Prerequisites
Go 1.21 or higher installed on your machine.

> Getting Started

Clone the repository:
bash
git clone https://github.com/val-async/golang-cli-app.git

$ cd dir

Install dependencies:
go mod tidy

Run the application:

$ go run cmd/todo/main.go

🧠 What I Learned
Database Lifecycles: How to properly use defer db.Close() and rows.Close() to prevent memory leaks.
SQL Injection Prevention: Using parameterized queries (? placeholders) for secure database interactions.
Refactoring: Transitioning a codebase from functional-style to a struct-based repository pattern for better maintainability.

🚧 Future Roadmap
Colorized Output: Integrating fatih/color for status highlights.
Search Feature: Implementing SQL LIKE queries to find specific tasks.
Unit Tests: Adding test coverage for core repository methods.

> val-async 🖤