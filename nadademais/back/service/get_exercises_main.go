package main

import (
    "cmp"
    "fmt"
    "os"
    "slices"
    "nadademais/model"
    "nadademais/repo"
    "encoding/json"
)

type GetExercisesResponse struct {
    Exercises []model.Exercise `json:"exercises"`
}

func CmpExercise(a, b model.Exercise) int {
    return cmp.Compare(a.Order, b.Order)
}

func main() {
    client := repo.Connect()
    exercises := repo.GetExercises(client, "ricardo.xavier", os.Args[1])
    slices.SortFunc(exercises, CmpExercise)
    fmt.Println(exercises)
    b, _ := json.Marshal(exercises)
    fmt.Println(string(b))
}
