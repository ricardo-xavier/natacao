package main

import (
    "nadademais/model"
    "nadademais/repo"

    "fmt"
    "net/http"
    "encoding/json"
    "github.com/aws/aws-lambda-go/events"
    "github.com/aws/aws-lambda-go/lambda"
)

type GetExecutionsResponse struct {
    Executions []model.Execution `json:"executions"`
}

func HandleRequest(req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
    fmt.Println("get_executions")
    fmt.Println(req)
    athleteId := "ricardo.xavier" //req.QueryStringParameters["athleteId"]
    exerciseId := req.QueryStringParameters["exerciseId"]
    fmt.Println("athleteId", athleteId)
    fmt.Println("exerciseId", exerciseId)
    client := repo.Connect()
    executions := repo.GetExecutions(client, athleteId, exerciseId)
    getExecutionsResponse := GetExecutionsResponse {
        Executions: executions,
    }
    body, err := json.Marshal(getExecutionsResponse)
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

