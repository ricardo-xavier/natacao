package model

type Training struct {
    AthleteId string `dynamodbav:"hash" json:"athleteId"`
    TrainingId string `dynamodbav:"sort" json:"trainingId"`
}

