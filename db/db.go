package db

import(
    "database/sql"
    "log"
    "os"

    _"github.com/lib/pq"
    "quote-api/models"
)

func AddQuote(db *sql.DB, text string, author string) error{
    _, err:=db.Query(`INSERT INTO quotes (text, author) VALUES ($1,$2)`, text, author)

    if err!=nil{
        log.Fatal("error: ", err)
    }
    return err
}

func DelQuote(db *sql.DB, id int64) error{
    _, err:=db.Query(`DELETE FROM quotes WHERE id=$1`, id)

    if err!=nil{
        log.Fatal("error: ", err)
    }
    return err
}

func GetQuote_id(db *sql.DB, id int64) ([]models.QuoteResponse, error){
    rows, err:=db.Query(`SELECT id, text, author, created_at FROM quotes WHERE id=$1`, id)

    if err!=nil{
        log.Fatal("error: ", err)
        return nil, err
    }
    defer rows.Close()

    var quotes []models.QuoteResponse // ← ОСНОВНОЙ СЛАЙС
    for rows.Next() {
        var q models.QuoteResponse // ← ОДНА ЗАПИСЬ
        err := rows.Scan(&q.Id, &q.Text, &q.Author, &q.Created_at) // ← ЧИТАЕМ В ПОЛЯ q
        if err != nil {
            log.Println("Ошибка сканирования:", err)
            continue
        }
        quotes = append(quotes, q) // ← ДОБАВЛЯЕМ ЗАПИСЬ В СЛАЙС
    }
    return quotes, nil
}

func GetQuote_random(db *sql.DB) ([]models.QuoteResponse, error){
    rows, err:=db.Query(`SELECT id, text, author, created_at FROM quotes ORDER BY RANDOM() LIMIT 1`)

    if err!=nil{
        log.Fatal("error: ", err)
        return nil, err
    }
    defer rows.Close()

    var quotes []models.QuoteResponse // ← ОСНОВНОЙ СЛАЙС
    for rows.Next() {
        var q models.QuoteResponse // ← ОДНА ЗАПИСЬ
        err := rows.Scan(&q.Id, &q.Text, &q.Author, &q.Created_at) // ← ЧИТАЕМ В ПОЛЯ q
        if err != nil {
            log.Println("Ошибка сканирования:", err)
            continue
        }
        quotes = append(quotes, q) // ← ДОБАВЛЯЕМ ЗАПИСЬ В СЛАЙС
    }
    return quotes, nil
}

func GetQuotes(db *sql.DB) ([]models.QuoteResponse, error){
    rows, err:=db.Query(`SELECT id, text, author, created_at FROM quotes`)

    if err!=nil{
        log.Fatal("error: ", err)
        return nil, err
    }
    defer rows.Close()

    var quotes []models.QuoteResponse // ← ОСНОВНОЙ СЛАЙС
    for rows.Next() {
        var q models.QuoteResponse // ← ОДНА ЗАПИСЬ
        err := rows.Scan(&q.Id, &q.Text, &q.Author, &q.Created_at) // ← ЧИТАЕМ В ПОЛЯ q
        if err != nil {
            log.Println("Ошибка сканирования:", err)
            continue
        }
        quotes = append(quotes, q) // ← ДОБАВЛЯЕМ ЗАПИСЬ В СЛАЙС
    }
    return quotes, nil
}

func InitDB() *sql.DB{
    connStr := os.Getenv("DATABASE_URL")
    if connStr == ""{
        connStr = "user=postgres password=36863686 dbname=quote_bot sslmode=disable"
    }

    db, err:= sql.Open("postgres", connStr)
    if err!=nil{
        log.Fatal("error db: ", err)
    }

    createTableSQL := `
    CREATE TABLE IF NOT EXISTS quotes(
        id SERIAL PRIMARY KEY,
        text TEXT NOT NULL,
        author TEXT NOT NULL,
        created_at TIMESTAMP DEFAULT NOW()
    );`

    _, err = db.Exec(createTableSQL)
    if err!=nil{
        log.Fatal("error create table:", err)
    }

    return db
}
