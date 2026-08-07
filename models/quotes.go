package models

import(
    "time"
)

type QuoteResponse struct{
    Id int `json: "id"`
    Text string `json: "text"`
    Author string `json: "author"`
    Created_at time.Time `json: "created_at"`
}
