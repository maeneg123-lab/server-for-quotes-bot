package handlers

import (
    "database/sql"
    "encoding/json"
    "net/http"
    "strconv"

    "quote-api/db"
    //"quote-api/models"
)

func GetQuote_id(w http.ResponseWriter, r *http.Request, dbConn *sql.DB){
    idstr := r.URL.Query().Get("id")
    if idstr == ""{
        http.Error(w, "error, id no", http.StatusBadRequest)
        return
    }

    id,err:=strconv.ParseInt(idstr, 10,64)
    if err!=nil{
        http.Error(w, "error, id not int", http.StatusBadRequest)
        return
    }

    quotes, err := db.GetQuote_id(dbConn, id)
    if err!=nil{
        http.Error(w, "error db", http.StatusInternalServerError)
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(quotes)
}