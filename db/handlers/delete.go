package handlers

import(
    "strconv"
    "database/sql"
    //"encoding/json"
    "fmt"
    //"log"
    "net/http"
    //"os"

    //"quote-api/models" // или "weather-go-api/models"
    "quote-api/db"     // или "weather-go-api/db"
)

func DelQuote(w http.ResponseWriter, r *http.Request, dbConn *sql.DB){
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


    err = db.DelQuote(dbConn,id)
    if err!=nil{
        http.Error(w, "error db:", http.StatusInternalServerError)
        return
    }
    fmt.Fprintf(w, "success! quote deleted!")
}
