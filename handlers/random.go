package handlers

import (
    "database/sql"
    "encoding/json"
    "net/http"
    //"strconv"

    "quote-api/db"
    //"quote-api/models"
)

func GetQuote_random(w http.ResponseWriter, r *http.Request, dbConn *sql.DB){
    quotes, err := db.GetQuote_random(dbConn)
    if err!=nil{
        http.Error(w, "error db", http.StatusInternalServerError)
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(quotes)
}