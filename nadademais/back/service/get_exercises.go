package main

import (
    "nadademais/model"
    "nadademais/repo"

    "cmp"
    "fmt"
    "slices"
    "net/http"
    "encoding/json"
    "github.com/aws/aws-lambda-go/events"
    "github.com/aws/aws-lambda-go/lambda"
)

type GetExercisesResponse struct {
    Exercises []model.Exercise `json:"exercises"`
}

func CmpExercise(a, b model.Exercise) int {
    return cmp.Compare(a.Order, b.Order)
}

func HandleRequest(req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
    fmt.Println("get_exercises")
    fmt.Println(req)
    athleteId := "ricardo.xavier" //req.QueryStringParameters["athleteId"]
    trainingId := req.QueryStringParameters["trainingId"]
    fmt.Println("athleteId", athleteId)
    fmt.Println("trainingId", trainingId)
    client := repo.Connect()
    exercises := repo.GetExercises(client, athleteId, trainingId)
    slices.SortFunc(exercises, CmpExercise)
    getExercisesResponse := GetExercisesResponse {
        Exercises: exercises,
    }
    body, err := json.Marshal(getExercisesResponse)
    if err != nil {
        panic(err)
    }
    resp := events.APIGatewayProxyResponse {
        Body: string(body),
        StatusCode: http.StatusOK,
    }
    resp.Headers = make(map[string]string)
    resp.Headers["Access-Control-Allow-Origin"] = "*"
    return resp, nil
}

func main() {
    lambda.Start(HandleRequest)
}

