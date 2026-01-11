package model

type Execution struct {
    ExerciseId string `dynamodbav:"hash" json:"exerciseId"`
    ExecutionDate string `dynamodbav:"sort" json:"executionDate"`
    Times []int `dynamodbav:"times" json:"times"`
}

