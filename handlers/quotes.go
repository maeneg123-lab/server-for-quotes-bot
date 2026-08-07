package handlers

import(
    "database/sql"
    //"encoding/json"
    "fmt"
    //"log"
    "net/http"
    //"os"

    //"quote-api/models" // или "weather-go-api/models"
    "quote-api/db"     // или "weather-go-api/db"
)

func AddQuote(w http.ResponseWriter, r *http.Request, dbConn *sql.DB){
    value := r.URL.Query()

    text := value.Get("text")
    author := value.Get("author")

    if text == ""{
        http.Error(w, "error, text no", http.StatusBadRequest)
        return
    }

    if author == ""{
        http.Error(w, "error, author no", http.StatusBadRequest)
        return
    }

    err := db.AddQuote(dbConn, text, author)
    if err!=nil{
        http.Error(w, "error db:", http.StatusInternalServerError)
        return
    }
    fmt.Fprintf(w, "success! quote added!")
}