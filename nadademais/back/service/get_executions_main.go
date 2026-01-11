package main

import (
    "fmt"
    "os"
    "nadademais/model"
    "nadademais/repo"
    "encoding/json"
)

type GetExecutionsResponse struct {
    Executions []model.Execution `json:"executions"`
}

func main() {
    client := repo.Connect()
    executions := repo.GetExecutions(client, "ricardo.xavier", os.Args[1])
    fmt.Println(executions)
    b, _ := json.Marshal(executions)
    fmt.Println(string(b))
}
