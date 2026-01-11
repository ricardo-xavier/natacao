package main

import (
    "fmt"
    "nadademais/model"
    "nadademais/repo"
    "encoding/json"
)

type GetTrainingsResponse struct {
    Trainings []model.Training `json:"trainings"`
}

func main() {
    client := repo.Connect()
    trainings := repo.GetTrainings(client, "ricardo.xavier")
    fmt.Println(trainings)
    b, _ := json.Marshal(trainings)
    fmt.Println(string(b))
}
