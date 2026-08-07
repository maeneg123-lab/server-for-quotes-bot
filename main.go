package main

import (
    "database/sql"
    "fmt"
    "log"
    "net/http"      // ✅ Правильно
    "os"

    "quote-api/db"       // Или "weather-go-api/db"
    "quote-api/handlers" // Или "weather-go-api/handlers"

    "github.com/joho/godotenv"
)

var dbConn *sql.DB

func main(){
    err:= godotenv.Load()
    if err!=nil{
        log.Println("file .env not found")
    }

    dbConn := db.InitDB()
    defer dbConn.Close()

    http.HandleFunc("/quote", func(w http.ResponseWriter, r *http.Request){
        handlers.AddQuote(w, r, dbConn)
    })

    http.HandleFunc("/quotes", func(w http.ResponseWriter, r *http.Request){
        handlers.GetQuotes(w,r,dbConn)
    })

    http.HandleFunc("/delete", func(w http.ResponseWriter, r *http.Request){
        handlers.DelQuote(w,r,dbConn)
    })

    http.HandleFunc("/random", func(w http.ResponseWriter, r *http.Request){
        handlers.GetQuote_random(w,r,dbConn)
    })

    http.HandleFunc("/quote_id", func(w http.ResponseWriter, r *http.Request){
        handlers.GetQuote_id(w,r,dbConn)
    })

    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }
    fmt.Printf("Сервер запущен на порту %s\n", port)
    log.Fatal(http.ListenAndServe(":"+port, nil))
}