# Go GORM Optimization: Solving N+1 Problem

This project is a REST API built with Go that focuses on database performance optimization, specifically addressing the common N+1 query problem.

## 🚀 The Problem: N+1
The N+1 problem occurs when an application makes N additional queries to fetch related data for N records fetched in an initial query. This leads to high latency and database overhead.

## 🛠️ The Solution: Eager Loading
I implemented **Eager Loading** using GORM's `.Preload()` method, reducing the number of queries from **N+1** down to only **2 queries**, regardless of the data size.

## Features
- **REST API** using Gin/Fiber.
- **Efficient CRUD** operations.
- **GORM Eager Loading** for relational data.
- **SQL Logging** for performance monitoring.

## Performance Comparison
(Tested with **10,000 Users** and **20,000 Posts**)

- **Before (N+1 Problem):** 
  - **Queries:** 10,001 queries (1 for All Users + 10,000 for each user's posts)
  - **Time:** ~2.5 Seconds (Very Slow)

- **After (Eager Loading Optimization):**
  - **Queries:** 2 queries (1 for All Users + 1 for All Posts)
  - **Time:** ~15 Milliseconds (Lightning Fast)

## How to Run
1. `go mod tidy`
2. `go run main.go`