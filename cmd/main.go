package main

import (
    "log"
    "resume-parser-api/internal/router"
)

func main() {
    r := router.SetupRouter()

    log.Println("Server running on port 8080")
    err := r.Run(":8080")
    if err != nil {
        log.Fatal("Failed to start server:", err)
    }
}