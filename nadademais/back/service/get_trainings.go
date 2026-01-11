package main

import (
    "nadademais/model"
    "nadademais/repo"

    "net/http"
    "encoding/json"
    "github.com/aws/aws-lambda-go/events"
    "github.com/aws/aws-lambda-go/lambda"
)

type GetTrainingsResponse struct {
    Trainings []model.Training `json:"trainings"`
}

func HandleRequest(req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
    client := repo.Connect()
    trainings := repo.GetTrainings(client, "ricardo.xavier")
    getTrainingsResponse := GetTrainingsResponse {
        Trainings: trainings,
    }
    body, err := json.Marshal(getTrainingsResponse)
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

